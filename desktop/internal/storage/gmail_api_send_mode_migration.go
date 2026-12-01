package storage

import (
	"database/sql"
	"fmt"
	"time"
)

func migrateGmailAPISendMode(db *sql.DB) error {
	return withAccountTableMigration(db, func(tx *sql.Tx) error {
		const columns = accountV7CopyColumns + `,protocol,jmap_session_url,jmap_account_id,
			jmap_email_state,jmap_mailbox_state,jmap_identity_id,jmap_push_state`
		for _, stmt := range []string{
			`CREATE TABLE accounts_v11 (` + accountsColumns + `,` + accountSendModeGmailAPI + `,` + jmapAccountColumns + `)`,
			`INSERT INTO accounts_v11 (` + columns + `) SELECT ` + columns + ` FROM accounts`,
			`DROP TABLE accounts`,
			`ALTER TABLE accounts_v11 RENAME TO accounts`,
		} {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("迁移 Gmail 发信通道: %w", err)
			}
		}
		_, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (11, ?)`, time.Now().UnixMilli())
		return err
	})
}
