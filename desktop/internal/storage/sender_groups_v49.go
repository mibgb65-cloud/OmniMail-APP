package storage

import (
	"database/sql"
	"time"
)

const senderGroupsVersion = 49

func migrateSenderGroups(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS sender_groups (
  email TEXT NOT NULL,
  name TEXT NOT NULL,
  PRIMARY KEY (email, name)
 );
 CREATE INDEX IF NOT EXISTS idx_msg_sender_group ON messages(
  lower(trim(sender_email)), trim(sender_name), received_at DESC, id DESC, folder, account_id, is_unread
 );`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		senderGroupsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
