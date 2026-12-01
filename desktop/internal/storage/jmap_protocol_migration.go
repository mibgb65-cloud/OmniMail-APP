package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

const accountV7CopyColumns = `id,name,short_tag,email,username,provider,provider_label,
	auth_mode,status,last_error,last_synced_at,sender_name,reply_to,signature,
	imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,cert_fingerprint,
	imap_idle,offline_window_days,is_default,created_at,send_mode`

func withAccountTableMigration(db *sql.DB, migrate func(*sql.Tx) error) (err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// PRAGMA 归属连接且不能在事务中修改；仅在本次迁移使用的连接上关闭级联删除。
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	defer func() {
		if _, restoreErr := conn.ExecContext(ctx, `PRAGMA foreign_keys=ON`); restoreErr != nil {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			err = errors.Join(err, restoreErr)
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := migrate(tx); err != nil {
		return err
	}
	if err := checkJMAPMigrationForeignKeys(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func migrateJMAPProtocol(db *sql.DB) error {
	return withAccountTableMigration(db, addJMAPColumns)
}

func addJMAPColumns(tx *sql.Tx) error {
	hasProtocol, err := tableHasColumn(tx, "accounts", "protocol")
	if err != nil {
		return err
	}
	if !hasProtocol {
		for _, stmt := range []string{
			`CREATE TABLE accounts_jmap (` + accountsColumns + `,` + accountSendModeJMAP + `,` + jmapAccountColumns + `)`,
			`INSERT INTO accounts_jmap (` + accountV7CopyColumns + `) SELECT ` + accountV7CopyColumns + ` FROM accounts`,
			`DROP TABLE accounts`,
			`ALTER TABLE accounts_jmap RENAME TO accounts`,
		} {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("重建邮箱账户表: %w", err)
			}
		}
	}
	columns := []struct{ table, name string }{
		{"remote_mailboxes", "remote_id"}, {"remote_mailboxes", "remote_role"},
		{"messages", "remote_msg_id"}, {"messages", "remote_blob_id"}, {"messages", "remote_thread_id"},
		{"attachments", "remote_blob_id"}, {"imap_op_queue", "remote_msg_id"},
	}
	for _, col := range columns {
		exists, err := tableHasColumn(tx, col.table, col.name)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := tx.Exec(`ALTER TABLE ` + col.table + ` ADD COLUMN ` + col.name + ` TEXT NOT NULL DEFAULT ''`); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(jmapRemoteIDIndex); err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (10, ?)`, time.Now().UnixMilli())
	return err
}

func checkJMAPMigrationForeignKeys(tx *sql.Tx) error {
	rows, err := tx.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return errors.New("邮箱账户迁移后外键完整性校验失败")
	}
	return rows.Err()
}
