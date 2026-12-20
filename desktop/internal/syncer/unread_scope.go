package syncer

import (
	"database/sql"
	"encoding/json"
	"maps"
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/search"
	"slices"
	"strings"
)

func mapKeys(m map[string]bool) []string { return slices.Sorted(maps.Keys(m)) }

func unreadWhere(s search.MarkAllReadScope) (string, []any, error) {
	s.AccountID = strings.TrimSpace(s.AccountID)
	s.LabelID = strings.TrimSpace(s.LabelID)
	s.Folder = strings.TrimSpace(s.Folder)
	for _, id := range []string{s.AccountID, s.LabelID} {
		if len(id) > 512 || strings.ContainsRune(id, '\x00') {
			return "", nil, apperr.New(apperr.CodeInvalidInput, "已读操作范围无效")
		}
	}
	switch s.Folder {
	case "", "all", "starred", "sent", "inbox", "archive", "spam", "trash", "snoozed", "drafts", "scheduled", "outbox":
	default:
		if !mailfolders.IsCustom(s.Folder) {
			return "", nil, apperr.New(apperr.CodeInvalidInput, "邮件文件夹无效")
		}
	}
	where := ` FROM messages m WHERE m.is_unread=1 AND m.folder NOT IN ('drafts','outbox','scheduled')`
	var args []any
	if s.View != nil {
		pred, params, err := search.UnreadViewPredicate(*s.View)
		if err != nil {
			return "", nil, err
		}
		if pred != "" {
			where += " AND (" + pred + ")"
			args = append(args, params...)
		}
	}
	if s.MailIDs != nil {
		if len(s.MailIDs) > 20000 {
			return "", nil, apperr.New(apperr.CodeInvalidInput, "所选邮件过多")
		}
		for _, id := range s.MailIDs {
			if id == "" || len(id) > 512 {
				return "", nil, apperr.New(apperr.CodeInvalidInput, "邮件 ID 无效")
			}
		}
		raw, _ := json.Marshal(s.MailIDs)
		where += ` AND m.id IN (SELECT value FROM json_each(?))`
		args = append(args, string(raw))
	}
	if s.AccountID != "" {
		where += ` AND m.account_id=?`
		args = append(args, s.AccountID)
	}
	if s.LabelID != "" || s.Folder == "" || s.Folder == "all" || s.Folder == "starred" {
		where += ` AND m.folder NOT IN ('trash','spam')`
		if s.LabelID != "" {
			where += ` AND EXISTS(SELECT 1 FROM message_labels ml WHERE ml.message_id=m.id AND ml.label_id=?)`
			args = append(args, s.LabelID)
		} else if s.Folder == "starred" {
			where += ` AND m.is_starred=1`
		}
	} else {
		where += ` AND m.folder=?`
		args = append(args, s.Folder)
	}
	return where, args, nil
}

func CountUnreadInScope(db *sql.DB, s search.MarkAllReadScope) (int, error) {
	where, args, err := unreadWhere(s)
	if err != nil {
		return 0, err
	}
	var n int
	err = db.QueryRow("SELECT count(*)"+where, args...).Scan(&n)
	return n, err
}

func MarkAllReadLocalAndQueue(db *sql.DB, s search.MarkAllReadScope) (search.MarkAllReadResult, []string, error) {
	out := search.MarkAllReadResult{MailIDs: []string{}}
	where, args, err := unreadWhere(s)
	if err != nil {
		return out, nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return out, nil, err
	}
	defer tx.Rollback()
	if s.SmallOnly {
		var n int
		if err := tx.QueryRow("SELECT count(*)"+where, args...).Scan(&n); err != nil {
			return out, nil, err
		}
		if n > 50 {
			return out, nil, apperr.New("ERR_MARK_ALL_CONFIRM", "未读数量已变化，请确认批量操作")
		}
	}
	rows, err := tx.Query("SELECT m.id,m.account_id,m.thread_id"+where, args...)
	if err != nil {
		return out, nil, err
	}
	ids, accs, err := applyReadRows(tx, rows, 0, "mark_read")
	if err != nil {
		return out, nil, err
	}
	if err = tx.Commit(); err != nil {
		return out, nil, err
	}
	return search.MarkAllReadResult{MailIDs: ids, UpdatedCount: len(ids)}, accs, nil
}

func applyReadRows(tx *sql.Tx, rows *sql.Rows, unread int, op string) ([]string, []string, error) {
	tids, accs := map[string]bool{}, map[string]bool{}
	ids := []string{}
	defer rows.Close()
	for rows.Next() {
		var id, a, t string
		if err := rows.Scan(&id, &a, &t); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		accs[a], tids[t] = true, true
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}
	for chunk := range slices.Chunk(ids, 400) {
		raw, _ := json.Marshal(chunk)
		if _, err := tx.Exec(`UPDATE messages SET is_unread=? WHERE id IN(SELECT value FROM json_each(?))`, unread, string(raw)); err != nil {
			return nil, nil, err
		}
		if err := enqueueMessageOps(tx, chunk, op, ""); err != nil {
			return nil, nil, err
		}
	}
	for tid := range tids {
		if err := mailproto.RefreshThreadStats(tx, tid); err != nil {
			return nil, nil, err
		}
	}
	return ids, mapKeys(accs), nil
}
