package syncer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/security"
	"slices"
)

type queuedOp struct {
	id             int64
	mb, op, target string
	uid            imap.UID
}

func FlushOpQueue(db *sql.DB, client *imapclient.Client, accountID string) {
	FlushOpQueueWithContext(context.Background(), db, client, accountID)
}

// FlushOpQueueWithContext 返回已清理的成功写回项数。本地邮件已乐观更新，队列确认本身不发 MailDelta。
func FlushOpQueueWithContext(ctx context.Context, db *sql.DB, client *imapclient.Client, accountID string) (confirmed int64) {
	rows, err := db.Query(`SELECT id,remote_mailbox,remote_uid,op_type,target_folder FROM imap_op_queue WHERE account_id=? ORDER BY id LIMIT 500`, accountID)
	if err != nil {
		return
	}
	boxes := map[string][]queuedOp{}
	var order []string
	for rows.Next() {
		var o queuedOp
		if err := rows.Scan(&o.id, &o.mb, &o.uid, &o.op, &o.target); err != nil {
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
			finishFlush(db, ops, err)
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
			finishFlush(db, ops, nil)
			continue
		}
		for _, group := range groupMailboxOps(ops) {
			for batch := range slices.Chunk(group, 200) {
				uids := make([]imap.UID, len(batch))
				for i, o := range batch {
					uids[i] = o.uid
				}
				err = runIMAPActionWithTimeout(ctx, client, imapFlushCmdTimeout, "FLUSH "+batch[0].op, func() error {
					return executeUIDGroup(db, client, accountID, batch, buildCompactUIDSet(uids))
				})
				confirmed += finishFlush(db, batch, err)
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
func finishFlush(db *sql.DB, ops []queuedOp, opErr error) int64 {
	raw := queueIDs(ops)
	const which = ` WHERE id IN (SELECT value FROM json_each(?))`
	if opErr == nil {
		if res, err := db.Exec(`DELETE FROM imap_op_queue`+which, raw); err == nil {
			n, _ := res.RowsAffected()
			return n
		}
		return 0
	}
	tx, err := db.Begin()
	if err != nil {
		return 0
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE imap_op_queue SET retry_count=retry_count+1,last_error=?`+which, security.RedactSensitive(opErr.Error()), string(raw)); err != nil {
		return 0
	}
	if _, err = tx.Exec(`DELETE FROM imap_op_queue`+which+` AND retry_count>=3`, string(raw)); err == nil {
		_ = tx.Commit()
	}
	return 0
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
		var dest string
		if err := db.QueryRow(`SELECT remote_name FROM remote_mailboxes WHERE account_id=? AND local_folder=? LIMIT 1`, account, o.target).Scan(&dest); err != nil {
			return err
		}
		if dest == o.mb {
			return nil
		}
		if c.Caps().Has(imap.CapMove) || c.Caps().Has(imap.CapIMAP4rev2) {
			_, err := c.Move(set, dest).Wait()
			return err
		}
		if !c.Caps().Has(imap.CapUIDPlus) {
			return errors.New("服务器不支持安全的区间移动")
		}
		if _, err := c.Copy(set, dest).Wait(); err != nil {
			return err
		}
		// COPY 已获确认；之后若 STORE/EXPUNGE 失败，重试只清理源邮件，不再重复复制。
		if _, err := db.Exec(`UPDATE imap_op_queue SET op_type='delete_perm' WHERE id IN(SELECT value FROM json_each(?))`, queueIDs(batch)); err != nil {
			return err
		}
		fallthrough
	case "delete_perm":
		if !c.Caps().Has(imap.CapUIDPlus) && !c.Caps().Has(imap.CapIMAP4rev2) {
			return errors.New("服务器不支持按 UID 安全清除邮件")
		}
		if err := store(imap.FlagDeleted, imap.StoreFlagsAdd); err != nil {
			return err
		}
		return c.UIDExpunge(set).Close()
	}
	return errors.New("未知的邮件同步操作")
}
