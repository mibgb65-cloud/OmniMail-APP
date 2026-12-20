package storage

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type legacyMigration struct {
	version int
	run     func(*sql.DB) error
}

func legacyMigrationSteps() []legacyMigration {
	return []legacyMigration{
		{2, migrateContactAliases},
		{3, migrateRemoteMailboxHistoryCursor},
		{4, migrateDraftInlineImages},
		{5, ensureMailTranslationMigration},
		{6, migrateUnreadScopeIndexes},
		{7, migrateAccountSendMode},
		{8, migrateMcpTables},
		{9, migrateMcpClientDetectedPeer},
		{10, migrateJMAPProtocol},
		{11, migrateGmailAPISendMode},
		{12, migrateOtpExtraction},
		{13, migrateChatParticipants},
		{14, migrateFullSyncJobs},
		{15, migrateLabelIndex},
		{16, migrateChatPerf},
		{17, migrateMcpAccess},
		{18, migrateAccountProxy},
		{19, migrateCalendarHubAfterProxy},
		{20, migrateAgentHarness},
		{21, migrateAccountSizeCoverIndexes},
		{22, migrateMailImportIndexes},
		{23, migrateAccountSignatureHTML},
		{24, migrateCalendarTodo},
		{25, migrateContactGroups},
		{26, migrateAgentActivity},
		{27, migrateAgentAutomations},
		{28, migrateIMAPFolders},
		{29, migrateMailWorkflows},
		{30, migrateEnterpriseDirectory},
		{31, migrateMailCounts},
		{32, migrateInviteSchedule},
		{33, migratePSTImport},
		{34, migrateEnterpriseMembersAliases},
		{35, migrateAutomationProposals},
		{36, migrateContactSync},
	}
}

// openLegacyDB 从 v1 基础结构按真实迁移顺序构建 v23/v25/v36 旧库，避免从新库删版本号。
func openLegacyDB(t *testing.T, dir string, maxVersion int) *sql.DB {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", buildSQLiteDSN(filepath.Join(dir, "mail.db")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at INTEGER NOT NULL
	)`); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for _, ddl := range allSchemaStatements() {
		if _, err := tx.Exec(ddl); err != nil {
			_ = tx.Rollback()
			t.Fatalf("旧库基础结构失败：%v", err)
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (1, ?)`, time.Now().UnixMilli()); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	seedDefaultLabels(db)
	for _, step := range legacyMigrationSteps() {
		if step.version > maxVersion {
			break
		}
		if !hasMigrationVersion(db, step.version) {
			if err := step.run(db); err != nil {
				t.Fatalf("旧库执行 v%d 迁移失败：%v", step.version, err)
			}
		}
	}
	var actual int
	if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&actual); err != nil || actual != maxVersion {
		t.Fatalf("旧库起点版本错误：max=%d err=%v，预期 %d", actual, err, maxVersion)
	}
	return db
}

func legacyTableExists(t *testing.T, db *sql.DB, table string) bool {
	t.Helper()
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)`, table).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func legacyHasColumn(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name=?`, table, column).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count > 0
}
