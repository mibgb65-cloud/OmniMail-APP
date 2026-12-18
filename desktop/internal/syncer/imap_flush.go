package syncer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/events"
)

type queuedOp struct {
	id             int64
	mb, op, target string
	uid            imap.UID
	retry          bool
}

func FlushOpQueue(db *sql.DB, client *imapclient.Client, accountID string) {
	FlushOpQueueWithContext(context.Background(), db, client, accountID)
}

// FlushOpQueueWithContext 返回已清理的成功写回项数。本地邮件已乐观更新，队列确认本身不发 MailDelta。
func FlushOpQueueWithContext(ctx context.Context, db *sql.DB, client *imapclient.Client, accountID string) int64 {
	return flushIMAPOps(ctx, db, client, accountID, nil)
}

func flushIMAPOps(ctx context.Context, db *sql.DB, client *imapclient.Client, accountID string, bus *events.Bus) (confirmed int64) {
	finish := func(ops []queuedOp, err error) int64 {
		n, restored := finishFlush(db, ops, err)
		emitSyncMailDelta(bus, db, events.MailDeltaPayload{AccountID: accountID, UpdatedIDs: restored})
		return n
	}
	rows, err := db.Query(`SELECT id,remote_mailbox,remote_uid,op_type,target_folder,retry_count>0 FROM imap_op_queue q WHERE account_id=? AND remote_uid>0
 AND NOT EXISTS (SELECT 1 FROM imap_op_queue p WHERE p.account_id=q.account_id AND p.message_id=q.message_id AND p.op_type='move' AND p.id<q.id) ORDER BY id LIMIT 500`, accountID)
	if err != nil {
		return
	}
	boxes := map[string][]queuedOp{}
	var order []string
	for rows.Next() {
		var o queuedOp
		if err := rows.Scan(&o.id, &o.mb, &o.uid, &o.op, &o.target, &o.retry); err != nil {
			rows.Close()
			return
		}
		if _, ok := boxes[o.mb]; !ok {
			order = append(order, o.mb)
		}
		boxes[o.mb] = append(boxes[o.mb], o)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return
	}
	rows.Close()
	for _, mb := range order {
		if ctx != nil && ctx.Err() != nil {
			return
		}
		ops := boxes[mb]
		sel, err := runIMAPWithTimeout(ctx, client, imapControlCmdTimeout, "FLUSH SELECT "+mb, func() (*imap.SelectData, error) {
			return client.Select(mb, nil).Wait()
		})
		if err != nil {
			finish(ops, err)
			if isConnectionLevelError(err) {
				return
			}
			continue
		}
		// 旧 UID 命名空间已作废；绝不能将它们写到重置后的另一封邮件上。
		var validity uint32
		e := db.QueryRow(`SELECT uid_validity FROM remote_mailboxes WHERE account_id=? AND remote_name=?`, accountID, mb).Scan(&validity)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return
		}
		if validity != 0 && sel.UIDValidity != 0 && validity != sel.UIDValidity {
			finish(ops, nil)
			continue
		}
		for _, group := range groupMailboxOps(ops) {
			for batch := range slices.Chunk(group, 200) {
				if batch[0].op == "move" && slices.ContainsFunc(batch, func(o queuedOp) bool { return o.retry }) {
					pending, removed, retryErr := checkMoveRetry(ctx, db, client, accountID, batch)
					if retryErr != nil {
						err = retryErr
						break
					}
					emitSyncMailDelta(bus, db, events.MailDeltaPayload{AccountID: accountID, RemovedIDs: removed})
					confirmed += int64(len(batch) - len(pending))
					batch = pending
					if len(batch) == 0 {
						continue
					}
				}
				err = runIMAPActionWithTimeout(ctx, client, imapFlushCmdTimeout, "FLUSH "+batch[0].op, func() error {
					return executeUIDGroup(db, client, accountID, batch, queuedUIDs(batch))
				})
				n := finish(batch, err)
				if err == nil && n == 0 && batch[0].op == "move" {
					n = int64(len(batch))
				}
				confirmed += n
				if err != nil {
					break
				}
			}
			if err != nil {
				break
			}
		}
		if err != nil && isConnectionLevelError(err) {
			return
		}
	}
	return
}

// 不同 UID 可合并；同一 UID 的后续指令只能放进更晚的组，以保留移动/删除的执行顺序。
func groupMailboxOps(ops []queuedOp) [][]queuedOp {
	type key struct{ op, target string }
	groups := [][]queuedOp{}
	lastGroup := map[key]int{}
	after := map[imap.UID]int{}
	for _, o := range ops {
		k := key{o.op, o.target}
		i, ok := lastGroup[k]
		if !ok || i < after[o.uid] {
			i = len(groups)
			groups = append(groups, nil)
			lastGroup[k] = i
		}
		groups[i] = append(groups[i], o)
		after[o.uid] = i + 1
	}
	return groups
}
func queueIDs(ops []queuedOp) string {
	ids := make([]int64, len(ops))
	for i, o := range ops {
		ids[i] = o.id
	}
	raw, _ := json.Marshal(ids)
	return string(raw)
}

func executeUIDGroup(db *sql.DB, c *imapclient.Client, account string, batch []queuedOp, set imap.UIDSet) error {
	o := batch[0]
	store := func(flag imap.Flag, op imap.StoreFlagsOp) error {
		return c.Store(set, &imap.StoreFlags{Op: op, Silent: true, Flags: []imap.Flag{flag}}, nil).Close()
	}
	switch o.op {
	case "mark_read":
		return store(imap.FlagSeen, imap.StoreFlagsAdd)
	case "mark_unread":
		return store(imap.FlagSeen, imap.StoreFlagsDel)
	case "star":
		return store(imap.FlagFlagged, imap.StoreFlagsAdd)
	case "unstar":
		return store(imap.FlagFlagged, imap.StoreFlagsDel)
	case "move":
		cleanup, err := moveUIDs(db, c, account, batch, set)
		if err != nil || !cleanup {
			return err
		}
		fallthrough
	case "move_cleanup", "delete_perm":
		canExpunge := c.Caps().Has(imap.CapUIDPlus) || c.Caps().Has(imap.CapIMAP4rev2)
		if !canExpunge && o.op == "delete_perm" {
			return errors.New("服务器不支持按 UID 安全清除邮件")
		}
		if err := store(imap.FlagDeleted, imap.StoreFlagsAdd); err != nil {
			return err
		}
		// 基础 IMAP 只能按 UID 标记删除。普通 EXPUNGE 和 CLOSE 会误清别的客户端标记的邮件。
		if !canExpunge {
			return nil
		}
		return c.UIDExpunge(set).Close()
	}
	return errors.New("未知的邮件同步操作")
}
