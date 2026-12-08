package storage

import (
	"database/sql"
	"fmt"
	"time"
)

const mailImportMigrationVersion = 22

const messageAccountRawSHADedupIndexDDL = `CREATE INDEX IF NOT EXISTS idx_msg_acc_raw_sha
	ON messages(account_id, raw_blob_sha256) WHERE raw_blob_sha256 != '';`

func migrateMailImportIndexes(db *sql.DB) error {
	return withAccountTableMigration(db, func(tx *sql.Tx) error {
		const columns = accountV7CopyColumns + `,protocol,jmap_session_url,jmap_account_id,
			jmap_email_state,jmap_mailbox_state,jmap_identity_id,jmap_push_state`
		for _, stmt := range []string{
			`CREATE TABLE accounts_v22 (` + accountsColumns + `,` + accountSendModeGmailAPI + `,` + accountProtocolV22Columns + `)`,
			`INSERT INTO accounts_v22 (` + columns + `) SELECT ` + columns + ` FROM accounts`,
			`DROP TABLE accounts`,
			`ALTER TABLE accounts_v22 RENAME TO accounts`,
		} {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("迁移本地归档账户协议约束: %w", err)
			}
		}

		hasCols, err := txHasAllColumns(tx, "messages", "account_id", "raw_blob_sha256")
		if err != nil {
			return err
		}
		if hasCols {
			if _, err := tx.Exec(messageAccountRawSHADedupIndexDDL); err != nil {
				return err
			}
		}
		_, err = tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
			mailImportMigrationVersion, time.Now().UnixMilli())
		return err
	})
}
