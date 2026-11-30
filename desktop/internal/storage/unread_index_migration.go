package storage

import (
	"database/sql"
	"time"
)

func migrateUnreadScopeIndexes(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_msg_unread_scope ON messages(is_unread,folder,account_id,remote_mailbox_id,remote_uid) WHERE is_unread=1;
	CREATE INDEX IF NOT EXISTS idx_imap_op_acc_msg ON imap_op_queue(account_id,message_id,op_type);`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (6, ?)`, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
