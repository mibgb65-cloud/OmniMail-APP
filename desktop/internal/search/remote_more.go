package search

import (
	"database/sql"
	"strings"

	"omnimail/internal/mailfolders"
)

// RemoteBackfillState 描述当前文件夹在远端 IMAP 服务器的剩余历史邮件统计。
type RemoteBackfillState struct {
	HasRemoteMore    bool
	RemoteTotalCount int
	LocalSyncedCount int
}

// IsRemoteFolder 判断文件夹是否对应远端 IMAP 邮箱，可支持向历史回溯。
func IsRemoteFolder(folder string) bool {
	switch strings.ToLower(strings.TrimSpace(folder)) {
	case "inbox", "sent", "drafts", "archive", "spam", "trash":
		return true
	default:
		return mailfolders.IsCustom(folder)
	}
}

// ComputeRemoteMoreForFolder 汇总指定账号范围与文件夹下远端邮箱的历史余量。
func ComputeRemoteMoreForFolder(db *sql.DB, accountIDs []string, folder string) RemoteBackfillState {
	st, _ := readRemoteMoreForFolder(db, accountIDs, folder, true)
	return st
}

func readRemoteMoreForFolder(db *sql.DB, accountIDs []string, folder string, needLocalCount bool) (RemoteBackfillState, error) {
	eff := strings.ToLower(strings.TrimSpace(folder))
	if eff == "" {
		eff = "inbox"
	}
	if !IsRemoteFolder(eff) {
		return RemoteBackfillState{}, nil
	}

	query := `
		SELECT rm.total_count, rm.oldest_uid, rm.history_exhausted,
		       CASE WHEN ? OR (rm.history_exhausted=0 AND rm.total_count>0 AND rm.oldest_uid<=1) THEN
		         (SELECT COUNT(*) FROM messages m WHERE m.account_id=rm.account_id AND m.remote_mailbox_id=rm.id)
		       ELSE 0 END AS local_cnt
		FROM remote_mailboxes rm
		WHERE rm.local_folder = ?`
	args := []any{needLocalCount, eff}
	if len(accountIDs) > 0 {
		ph := make([]string, len(accountIDs))
		for i, id := range accountIDs {
			ph[i] = "?"
			args = append(args, id)
		}
		query += ` AND rm.account_id IN (` + strings.Join(ph, ",") + `)`
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return RemoteBackfillState{}, err
	}
	defer rows.Close()

	var st RemoteBackfillState
	for rows.Next() {
		var total, oldest, exhausted, localCnt int
		if err := rows.Scan(&total, &oldest, &exhausted, &localCnt); err != nil {
			return RemoteBackfillState{}, err
		}
		st.RemoteTotalCount += total
		st.LocalSyncedCount += localCnt
		if exhausted == 0 && total > 0 && (oldest > 1 || total > localCnt) {
			st.HasRemoteMore = true
		}
	}
	if err := rows.Err(); err != nil {
		return RemoteBackfillState{}, err
	}
	return st, nil
}

func computePageRemoteMore(db *sql.DB, q MailSearchQuery) (RemoteBackfillState, error) {
	hasSearch := strings.TrimSpace(q.Keyword) != "" ||
		strings.TrimSpace(q.From) != "" ||
		strings.TrimSpace(q.To) != "" ||
		q.DateFrom > 0 ||
		q.DateTo > 0 ||
		len(q.LabelIDs) > 0
	if hasSearch || q.ExactSender != nil {
		return RemoteBackfillState{}, nil
	}
	eff := strings.ToLower(strings.TrimSpace(q.Folder))
	if eff == "" {
		eff = "inbox"
	}
	if eff == "starred" || eff == "all" || strings.EqualFold(strings.TrimSpace(q.Tab), "starred") {
		return RemoteBackfillState{}, nil
	}
	// 只返回服务器余量标志的列表页，在已同步完成时直接跳过本地逐封计数。
	return readRemoteMoreForFolder(db, q.AccountIDs, eff, false)
}
