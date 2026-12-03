package storage

import "database/sql"

// SaveChatDigest 必须与对应邮件写入在同一事务中，且在正文更新触发器之后执行。
func SaveChatDigest(tx *sql.Tx, id string, automated bool, preview string, richLayout bool, version int) error {
	_, err := tx.Exec(`INSERT OR REPLACE INTO message_chat_digest
		(message_id, is_automated, chat_preview, rich_layout, digest_ver) VALUES (?, ?, ?, ?, ?)`,
		id, automated, preview, richLayout, version)
	return err
}
