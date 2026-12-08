package storage

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

func buildSQLiteDSN(dbPath string) string {
	q := url.Values{}
	q.Add("_txlock", "immediate")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(ON)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "temp_store(MEMORY)")
	q.Add("_pragma", "cache_size(-16000)")
	return dbPath + "?" + q.Encode()
}

// OpenProfileDB 打开当前本地空间的 SQLite 数据库并执行全量表结构迁移。
func OpenProfileDB(profileDir string) (*sql.DB, error) {
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(profileDir, "mail.db")
	db, err := sql.Open("sqlite", buildSQLiteDSN(dbPath))
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA temp_store = MEMORY;",
		"PRAGMA cache_size = -16000;",
	}
	for _, stmt := range pragmas {
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("初始化 SQLite PRAGMA 失败: %w", err)
		}
	}
	if err := RunMigrations(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// CheckpointAndClose 执行 WAL 截断落盘并安全关闭数据库连接，避免空间切换或迁移残留锁。
func CheckpointAndClose(db *sql.DB) error {
	if db == nil {
		return nil
	}
	_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
	return db.Close()
}

func hasMigrationVersion(db *sql.DB, version int) bool {
	var found int
	return db.QueryRow(`SELECT 1 FROM schema_migrations WHERE version=?`, version).Scan(&found) == nil && found == 1
}

func RunMigrations(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at INTEGER NOT NULL
	);`); err != nil {
		return err
	}
	if !hasMigrationVersion(db, 1) {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		for _, ddl := range allSchemaStatements() {
			if _, err := tx.Exec(ddl); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("执行 Schema 迁移失败: %w", err)
			}
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (1, ?)`, time.Now().UnixMilli()); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		seedDefaultLabels(db)
	}
	if !hasMigrationVersion(db, 2) {
		if err := migrateContactAliases(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 3) {
		if err := migrateRemoteMailboxHistoryCursor(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 4) {
		if err := migrateDraftInlineImages(db); err != nil {
			return err
		}
	}
	if err := ensureMailTranslationMigration(db); err != nil {
		return err
	}
	if !hasMigrationVersion(db, 6) {
		if err := migrateUnreadScopeIndexes(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 7) {
		if err := migrateAccountSendMode(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 8) {
		if err := migrateMcpTables(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 9) {
		if err := migrateMcpClientDetectedPeer(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 10) {
		if err := migrateJMAPProtocol(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, 11) {
		if err := migrateGmailAPISendMode(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, otpMigrationVersion) {
		if err := migrateOtpExtraction(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, chatParticipantsMigrationVersion) {
		if err := migrateChatParticipants(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, fullSyncJobsMigrationVersion) {
		if err := migrateFullSyncJobs(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, labelIndexMigrationVersion) {
		if err := migrateLabelIndex(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, chatPerfMigrationVersion) {
		if err := migrateChatPerf(db); err != nil {
			return err
		}
	}
	if !hasMigrationVersion(db, mcpAccessMigrationVersion) {
		if err := migrateMcpAccess(db); err != nil {
			return err
		}
	}
	tailMigrations := []struct {
		ver int
		fn  func(*sql.DB) error
	}{
		{accountProxyMigrationVersion, migrateAccountProxy},
		{calendarHubMigrationVersion, migrateCalendarHubAfterProxy},
		{agentHarnessMigrationVersion, migrateAgentHarness},
		{accountSizeCoverMigrationVersion, migrateAccountSizeCoverIndexes},
		{mailImportMigrationVersion, migrateMailImportIndexes},
		{signatureHTMLMigrationVersion, migrateAccountSignatureHTML},
	}
	for _, m := range tailMigrations {
		if !hasMigrationVersion(db, m.ver) {
			if err := m.fn(db); err != nil {
				return err
			}
		}
	}
	return nil
}
