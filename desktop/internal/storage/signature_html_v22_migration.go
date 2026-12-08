package storage

import (
	"database/sql"
	"fmt"
	"time"
)

const signatureHTMLMigrationVersion = 22

func runPostV20Migrations(db *sql.DB) error {
	if !hasMigrationVersion(db, accountSizeCoverMigrationVersion) {
		if err := migrateAccountSizeCoverIndexes(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, signatureHTMLMigrationVersion) {
		return migrateAccountSignatureHTML(db)
	}
	return nil
}

// migrateAccountSignatureHTML 幂等为 accounts 表补充 signature_html 字段，支持富文本与 HTML 邮件签名持久化。
func migrateAccountSignatureHTML(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	hasCol, err := tableHasColumn(tx, "accounts", "signature_html")
	if err != nil {
		return fmt.Errorf("检查 accounts.signature_html 列失败: %w", err)
	}
	if !hasCol {
		if _, err := tx.Exec(`ALTER TABLE accounts ADD COLUMN signature_html TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("添加 accounts.signature_html 列失败: %w", err)
		}
	}

	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		signatureHTMLMigrationVersion,
		time.Now().UnixMilli(),
	); err != nil {
		return err
	}
	return tx.Commit()
}
