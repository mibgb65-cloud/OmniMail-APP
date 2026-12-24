package storage

import (
	"database/sql"
	"time"
)

const imapBodyRetriesVersion = 48

func migrateIMAPBodyRetries(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`CREATE TABLE IF NOT EXISTS imap_body_retries (
        mailbox_id TEXT NOT NULL REFERENCES remote_mailboxes(id) ON DELETE CASCADE ON UPDATE CASCADE,
        uid_validity INTEGER NOT NULL,
        remote_uid INTEGER NOT NULL,
        failures INTEGER NOT NULL,
        retry_at INTEGER NOT NULL DEFAULT 0,
        PRIMARY KEY(mailbox_id,uid_validity,remote_uid)
    );
    CREATE INDEX IF NOT EXISTS imap_body_due ON imap_body_retries(retry_at) WHERE retry_at>0;`)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES (?,?)`,
		imapBodyRetriesVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
