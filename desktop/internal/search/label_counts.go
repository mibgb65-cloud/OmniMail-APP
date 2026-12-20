package search

import (
	"database/sql"
	"strings"
)

// GetScopedCounts 为侧栏补充标签总数；标签查询失败不影响文件夹计数。
func GetScopedCounts(db *sql.DB, accountID string) (FolderCounts, error) {
	out, err := GetFolderCounts(db, accountID)
	if err != nil {
		return out, err
	}
	accountID = strings.TrimSpace(accountID)
	if accountID != "" {
		out.OtherFolderUnread, err = otherFolderUnread(db, accountID)
		if err != nil {
			return out, err
		}
	}
	if err := loadLabelCounts(db, accountID, out.Labels); err != nil {
		clear(out.Labels)
	}
	return out, nil
}

// 与侧栏标签列表的 all/all 作用域一致：不限制 messages 的文件夹，也不读取本地 drafts 表。
func labelCountsQuery(accountID string) (string, []any) {
	// 固定从标签关联表开始，按索引的标签顺序分组，避免临时 B-Tree。
	const from = `SELECT ml.label_id, COUNT(1) FROM message_labels ml CROSS JOIN messages m ON m.id = ml.message_id`
	const group = ` GROUP BY ml.label_id`
	if accountID != "" {
		return from + ` WHERE m.account_id = ?` + group, []any{accountID}
	}
	return from + group, nil
}

func loadLabelCounts(db *sql.DB, accountID string, counts map[string]int) error {
	query, args := labelCountsQuery(accountID)
	rows, err := db.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var labelID string
		var count int
		if err := rows.Scan(&labelID, &count); err != nil {
			return err
		}
		if count > 0 {
			counts[labelID] = count
		}
	}
	return rows.Err()
}
