package syncer

import (
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/mailproto"
)

func deleteLocalDraftRecord(tx *sql.Tx, mailID string) {
	if draftID, ok := strings.CutPrefix(strings.TrimSpace(mailID), "draftmsg-"); ok && draftID != "" {
		_, _ = tx.Exec(`DELETE FROM draft_inline_images WHERE draft_id=?`, draftID)
		_, _ = tx.Exec(`DELETE FROM drafts WHERE id=?`, draftID)
	}
}

func SnoozeLocal(db *sql.DB, mailIDs []string, wakeUpUnixMs int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := SnoozeTx(tx, mailIDs, wakeUpUnixMs); err != nil {
		return err
	}
	return tx.Commit()
}

func SnoozeTx(tx *sql.Tx, mailIDs []string, wakeUpUnixMs int64) error {
	if err := checkImportPending(tx, mailIDs); err != nil {
		return err
	}
	for _, id := range mailIDs {
		var err error
		if wakeUpUnixMs == 0 {
			// 取消推迟只恢复仍在稍后处理中的邮件，保留主动设置的已读状态。
			folder := "inbox"
			if strings.HasPrefix(id, "draftmsg-") {
				folder = "drafts"
			}
			_, err = tx.Exec(`UPDATE messages SET folder=?,snooze_until=0 WHERE id=? AND folder='snoozed'`, folder, id)
		} else {
			_, err = tx.Exec(`UPDATE messages SET folder='snoozed',snooze_until=? WHERE id=?`, wakeUpUnixMs, id)
		}
		if err != nil {
			return err
		}
	}
	refreshThreadsByMailIDs(tx, mailIDs)
	return nil
}

func wakeDueSnoozed(db *sql.DB) []string {
	nowMs := time.Now().UnixMilli()
	rows, err := db.Query(`SELECT id, thread_id FROM messages WHERE folder='snoozed' AND snooze_until > 0 AND snooze_until <= ?`, nowMs)
	if err != nil {
		return nil
	}
	var ids, tids []string
	for rows.Next() {
		var id, tid string
		if rows.Scan(&id, &tid) == nil {
			ids = append(ids, id)
			tids = append(tids, tid)
		}
	}
	_ = rows.Close()
	if len(ids) == 0 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return nil
	}
	for _, id := range ids {
		if strings.HasPrefix(strings.TrimSpace(id), "draftmsg-") {
			_, _ = tx.Exec(`UPDATE messages SET folder='drafts', is_unread=0, snooze_until=0 WHERE id=?`, id)
		} else {
			_, _ = tx.Exec(`UPDATE messages SET folder='inbox', is_unread=1, snooze_until=0 WHERE id=?`, id)
		}
	}
	for _, tid := range tids {
		_ = mailproto.RefreshThreadStats(tx, tid)
	}
	_ = tx.Commit()
	return ids
}
