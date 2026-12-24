package search

import (
	"database/sql"
	"strings"
)

func folderCountsSQL(accountFilter string) string {
	return `SELECT account_id, folder, SUM(total), SUM(is_unread*total), SUM(is_starred*total)
        FROM mail_folder_counts` + accountFilter + ` GROUP BY account_id, folder`
}

// 普通列表的筛选条件只涉及计数表里的账户、文件夹、未读和星标。
func messageCountSQL(q MailSearchQuery, where string) string {
	if strings.TrimSpace(q.Keyword) == "" && q.From == "" && q.To == "" && q.DateFrom <= 0 && q.DateTo <= 0 && len(q.LabelIDs) == 0 &&
		q.ExactSender == nil && q.Tab != "attachments" && (q.HasAttachment == nil || !*q.HasAttachment) {
		return "SELECT coalesce(sum(m.total),0) FROM mail_folder_counts m" + where
	}
	return "SELECT COUNT(*) FROM messages m" + where
}

// 侧栏可同时展开多个邮箱。自定义目录 ID 已包含账户身份，单独返回其余邮箱的未读数。
func otherFolderUnread(db *sql.DB, accountID string) (map[string]int, error) {
	rows, err := db.Query(`SELECT folder, total FROM mail_folder_counts
		WHERE account_id <> ? AND is_unread = 1 AND folder GLOB 'imap:*'`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := make(map[string]int)
	for rows.Next() {
		var folder string
		var total int
		if err := rows.Scan(&folder, &total); err != nil {
			return nil, err
		}
		counts[folder] += total
	}
	return counts, rows.Err()
}

// GetFolderCounts 只统计文件夹，供同步事件和系统角标使用。
func GetFolderCounts(db *sql.DB, accountID string) (FolderCounts, error) {
	out := FolderCounts{Counts: make(map[string]int), Totals: make(map[string]int), Labels: make(map[string]int)}
	accID := strings.TrimSpace(accountID)
	accFilter, args := "", []any(nil)
	if accID != "" {
		accFilter, args = " WHERE account_id = ?", []any{accID}
	}
	rows, err := db.Query(folderCountsSQL(accFilter), args...)
	if err != nil {
		return out, err
	}
	var starred int
	for rows.Next() {
		var account, f string
		var tot, unread, star int
		if err := rows.Scan(&account, &f, &tot, &unread, &star); err != nil {
			rows.Close()
			return out, err
		}
		out.Totals[f] += tot
		switch f {
		// 草稿箱与列表共用可见邮件汇总，避免把仅供编辑或撤销发送的记录计入角标。
		case "drafts", "outbox", "scheduled", "snoozed":
			out.Counts[f] += tot
		default:
			out.Counts[f] += unread
		}
		if f != "trash" && f != "spam" {
			starred += star
		}
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	out.Counts["starred"], out.Totals["starred"] = starred, starred
	return out, nil
}
