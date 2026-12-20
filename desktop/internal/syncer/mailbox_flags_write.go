package syncer

import (
	"database/sql"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/mailproto"
)

func reconcileFlagChunk(db *sql.DB, accID, mbID string, requested []imap.UID, local map[imap.UID]localFlagState, fetched []*imapclient.FetchMessageBuffer, delta *syncMessageChanges) error {
	seen := make(map[imap.UID]bool, len(fetched))
	requestedSet := make(map[imap.UID]bool, len(requested))
	for _, uid := range requested {
		requestedSet[uid] = true
	}
	hasFlagDiff := false
	for _, fm := range fetched {
		if !requestedSet[fm.UID] || slices.Contains(fm.Flags, imap.FlagDeleted) {
			continue
		}
		seen[fm.UID] = true
		unread, star := !slices.Contains(fm.Flags, imap.FlagSeen), slices.Contains(fm.Flags, imap.FlagFlagged)
		if ls := local[fm.UID]; ls.unread != unread || ls.star != star {
			hasFlagDiff = true
		}
	}
	if !hasFlagDiff && len(seen) == len(requested) {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	tids := map[string]bool{}
	var updated, removed []string
	for _, fm := range fetched {
		if !seen[fm.UID] || slices.Contains(fm.Flags, imap.FlagDeleted) {
			continue
		}
		ls := local[fm.UID]
		unread := !slices.Contains(fm.Flags, imap.FlagSeen)
		star := slices.Contains(fm.Flags, imap.FlagFlagged)
		if unread == ls.unread && star == ls.star {
			continue
		}
		// 不覆盖网络往返期间发生的本地标记；只有有效值真的变化才写入。
		const canRead = `(is_unread=? AND is_unread<>? AND NOT EXISTS(SELECT 1 FROM imap_op_queue WHERE account_id=? AND message_id=messages.id AND op_type IN ('mark_read','mark_unread')))`
		const canStar = `(is_starred=? AND is_starred<>? AND NOT EXISTS(SELECT 1 FROM imap_op_queue WHERE account_id=? AND message_id=messages.id AND op_type IN ('star','unstar')))`
		res, err := tx.Exec(`UPDATE messages SET is_unread=CASE WHEN `+canRead+` THEN ? ELSE is_unread END,
			is_starred=CASE WHEN `+canStar+` THEN ? ELSE is_starred END
			WHERE id=? AND remote_mailbox_id=? AND remote_uid=? AND (`+canRead+` OR `+canStar+`)`,
			ls.unread, unread, accID, unread, ls.star, star, accID, star,
			ls.id, mbID, fm.UID, ls.unread, unread, accID, ls.star, star, accID)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n > 0 {
			updated = append(updated, ls.id)
			tids[ls.thread] = true
		}
	}
	// 已标记删除的邮件在基础 IMAP 服务器上可能保留到下次清理。
	var missing []imap.UID
	for _, uid := range requested {
		if seen[uid] {
			continue
		}
		ls := local[uid]
		missing = append(missing, uid)
		ok, err := deleteMissingMailboxMessage(tx, mbID, uid, ls.id)
		if err != nil {
			return err
		}
		if ok {
			removed = append(removed, ls.id)
			tids[ls.thread] = true
		}
	}
	if len(missing) != 0 {
		if err := recoverMissingMoves(tx, accID, mbID, missing, &removed); err != nil {
			return err
		}
	}
	for tid := range tids {
		if err := mailproto.RefreshThreadStats(tx, tid); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if delta != nil {
		delta.updated = append(delta.updated, updated...)
		delta.removed = append(delta.removed, removed...)
	}
	return nil
}

func deleteMissingMailboxMessage(tx *sql.Tx, mbID string, uid imap.UID, id string) (bool, error) {
	res, err := tx.Exec(`DELETE FROM messages WHERE id=? AND remote_mailbox_id=? AND remote_uid=?`+removableMissingMessage, id, mbID, uid)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	_, err = tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, id)
	return err == nil, err
}
