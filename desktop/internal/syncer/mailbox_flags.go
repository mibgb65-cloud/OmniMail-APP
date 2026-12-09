package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"sort"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const (
	flagsChunkSize     = 50
	maxFlagSyncInspect = 240
)

// buildCompactUIDSet 将离散 UID 列表排序去重并压缩为连续区间集合，大幅缩减 QQ 邮箱等服务端的指令长度。
func buildCompactUIDSet(uids []imap.UID) imap.UIDSet {
	var set imap.UIDSet
	if len(uids) == 0 {
		return set
	}
	sorted := make([]imap.UID, 0, len(uids))
	for _, u := range uids {
		if u > 0 {
			sorted = append(sorted, u)
		}
	}
	if len(sorted) == 0 {
		return set
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	start, prev := sorted[0], sorted[0]
	for i := 1; i < len(sorted); i++ {
		u := sorted[i]
		if u == prev {
			continue
		}
		if u == prev+1 {
			prev = u
			continue
		}
		set.AddRange(start, prev)
		start, prev = u, u
	}
	set.AddRange(start, prev)
	return set
}

// syncExistingFlags 按 50 封分片并压缩连续 UID 区间同步已读/星标状态，限制单轮历史未读全扫上限并附带命令超时。
func syncExistingFlags(cli *imapclient.Client, db *sql.DB, accID, mbID string, lastUID uint32) error {
	return syncExistingFlagsWithContext(context.Background(), cli, db, accID, mbID, lastUID, nil)
}

// UID 保留为过滤条件，不让 SQLite 用 UID 范围索引替代按接收时间顺序的覆盖扫描。
const mailboxFlagRangeSQL = `SELECT id,thread_id,remote_uid,is_unread,is_starred FROM messages
	WHERE account_id=?1 AND remote_mailbox_id=?2 AND +remote_uid BETWEEN 1 AND ?3`
const mailboxRecentFlagsSQL = mailboxFlagRangeSQL + ` ORDER BY received_at DESC LIMIT 120`
const mailboxUnreadFlagsSQL = mailboxFlagRangeSQL + ` AND is_unread=1 ORDER BY received_at DESC LIMIT ?4`
const mailboxFlagsSQL = `WITH recent AS (` + mailboxRecentFlagsSQL + `), unread AS (` + mailboxUnreadFlagsSQL + `)
	SELECT * FROM recent UNION SELECT * FROM unread`

type localFlagState struct {
	id, thread   string
	unread, star bool
}

func syncExistingFlagsWithContext(ctx context.Context, cli *imapclient.Client, db *sql.DB, accID, mbID string, lastUID uint32, delta *syncMessageChanges) error {
	rows, err := db.Query(mailboxFlagsSQL, accID, mbID, lastUID, maxFlagSyncInspect)
	if err != nil {
		return err
	}
	localMap := make(map[imap.UID]localFlagState)
	var uids []imap.UID
	for rows.Next() {
		var id, thread string
		var uid uint32
		var uInt, sInt int
		if err := rows.Scan(&id, &thread, &uid, &uInt, &sInt); err != nil {
			rows.Close()
			return err
		}
		if uid <= lastUID {
			u := imap.UID(uid)
			if _, exists := localMap[u]; !exists {
				localMap[u] = localFlagState{id: id, thread: thread, unread: uInt != 0, star: sInt != 0}
				uids = append(uids, u)
			}
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(uids) == 0 {
		return nil
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })

	for offset := 0; offset < len(uids); offset += flagsChunkSize {
		end := minInt(offset+flagsChunkSize, len(uids))
		chunkSet := buildCompactUIDSet(uids[offset:end])
		fetched, fErr := runIMAPWithTimeout(ctx, cli, imapFlagsCmdTimeout, "FLAGS FETCH", func() ([]*imapclient.FetchMessageBuffer, error) {
			return cli.Fetch(chunkSet, &imap.FetchOptions{UID: true, Flags: true}).Collect()
		})
		if fErr != nil {
			if err := imapCancellation(ctx, fErr); err != nil {
				return err
			}
			return fmt.Errorf("同步邮件状态标志失败(UID 分片 %d-%d): %w", offset, end, fErr)
		}
		if err := reconcileFlagChunk(db, accID, mbID, uids[offset:end], localMap, fetched, delta); err != nil {
			return err
		}
	}
	return nil
}
