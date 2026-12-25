package storage

import (
	"database/sql"
	"time"
)

const mailWorkflowsVersion = 29

func migrateMailWorkflows(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ensureMailWorkflowsSchema(tx); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`, mailWorkflowsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

// ensureMailWorkflowsSchema 建齐待回复提醒与已回复记录结构，供 v29 初始化与旧结构修复复用。
func ensureMailWorkflowsSchema(tx *sql.Tx) error {
	if _, err := tx.Exec(`
 CREATE INDEX IF NOT EXISTS idx_msg_folder_cursor ON messages(folder, received_at DESC, id DESC);
 CREATE INDEX IF NOT EXISTS idx_msg_account_cursor ON messages(account_id, folder, received_at DESC, id DESC);
 CREATE TABLE IF NOT EXISTS smart_filing (
   account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
   incoming INTEGER NOT NULL DEFAULT 0, outgoing INTEGER NOT NULL DEFAULT 0,
   outgoing_since INTEGER NOT NULL DEFAULT 0
 );
 CREATE TABLE IF NOT EXISTS reply_reminders (
   message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
   due_at INTEGER NOT NULL, days INTEGER NOT NULL CHECK(days BETWEEN 1 AND 365),
   notified_at INTEGER NOT NULL DEFAULT 0, shown_at INTEGER NOT NULL DEFAULT 0
 );
 CREATE INDEX IF NOT EXISTS idx_reply_reminders_due ON reply_reminders(notified_at,due_at);
 CREATE TABLE IF NOT EXISTS answered_messages (
   message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE
 ) WITHOUT ROWID;
 CREATE TRIGGER IF NOT EXISTS resolve_reply_reminder AFTER INSERT ON answered_messages BEGIN
   DELETE FROM reply_reminders WHERE message_id=NEW.message_id;
 END;
 CREATE TRIGGER IF NOT EXISTS clear_discarded_reminder AFTER UPDATE OF folder ON messages
 WHEN NEW.folder IN ('trash','spam') AND OLD.folder<>NEW.folder BEGIN
   DELETE FROM reply_reminders WHERE message_id=NEW.id;
 END;`); err != nil {
		return err
	}
	hasShown, err := tableHasColumn(tx, "reply_reminders", "shown_at")
	if err != nil {
		return err
	}
	if !hasShown {
		if _, err := tx.Exec(`ALTER TABLE reply_reminders ADD COLUMN shown_at INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	hasOutbox, err := txHasAllColumns(tx, "outbox_jobs", "message_id", "state", "draft_id", "account_id")
	if err != nil {
		return err
	}
	if hasOutbox {
		if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_outbox_message ON outbox_jobs(message_id);
 CREATE TRIGGER IF NOT EXISTS clear_sent_reminder AFTER UPDATE OF state ON outbox_jobs
 WHEN NEW.state='sent' AND OLD.state<>'sent' AND NEW.draft_id<>'' BEGIN
   INSERT OR IGNORE INTO answered_messages(message_id)
     SELECT d.reply_to_mail_id FROM drafts d JOIN messages m ON m.id=d.reply_to_mail_id
     WHERE d.id=NEW.draft_id AND d.mode IN ('reply','reply-all') AND m.account_id=NEW.account_id;
 END;`); err != nil {
			return err
		}
	}
	return nil
}
