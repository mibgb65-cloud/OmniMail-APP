package storage

import (
	"database/sql"
	"time"
)

const contactSyncVersion = 36

// 一个工作空间只选一个同步邮箱，进度与待确认的变更同时提交。移除邮箱时级联清理。
func migrateContactSync(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`CREATE TABLE IF NOT EXISTS contact_sync (
 slot INTEGER PRIMARY KEY CHECK(slot=1), account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 mailbox TEXT NOT NULL, generation TEXT NOT NULL, validity INTEGER NOT NULL DEFAULT 0,
 last_uid INTEGER NOT NULL DEFAULT 0, last_success INTEGER NOT NULL DEFAULT 0,
 dirty INTEGER NOT NULL DEFAULT 1, state BLOB, pending BLOB)`); err != nil {
		return err
	}
	for _, table := range []string{"contacts", "contact_groups", "contact_aliases"} {
		var exists bool
		if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)", table).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			continue
		}
		for _, op := range []string{"INSERT", "DELETE", "UPDATE"} {
			event := op
			condition := ""
			if table == "contacts" && op == "UPDATE" {
				// 收发邮件只改变往来计数时无需连接 IMAP。
				condition = " WHEN OLD.name IS NOT NEW.name OR OLD.email IS NOT NEW.email OR OLD.company IS NOT NEW.company" +
					" OR OLD.title IS NOT NEW.title OR OLD.phone IS NOT NEW.phone OR OLD.note IS NOT NEW.note" +
					" OR OLD.groups_json IS NOT NEW.groups_json OR OLD.is_vip IS NOT NEW.is_vip OR OLD.is_blocked IS NOT NEW.is_blocked"
			}
			statement := "CREATE TRIGGER IF NOT EXISTS contact_sync_" + table + "_" + op + " AFTER " + event + " ON " + table + condition +
				" BEGIN UPDATE contact_sync SET dirty=1 WHERE dirty=0; END"
			if _, err = tx.Exec(statement); err != nil {
				return err
			}
		}
	}
	if _, err = tx.Exec("INSERT INTO schema_migrations(version,applied_at) VALUES(?,?)", contactSyncVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
