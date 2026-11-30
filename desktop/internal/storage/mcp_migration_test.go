package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestMcpMigrationV8UpgradeIdempotentAndCascade(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "mail.db")
	db, err := sql.Open("sqlite", buildSQLiteDSN(dbPath))
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	defer CheckpointAndClose(db)

	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		t.Fatalf("启用外键失败: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL);`); err != nil {
		t.Fatal(err)
	}
	for _, ddl := range allSchemaStatements() {
		if _, err := db.Exec(ddl); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UnixMilli()
	for v := 1; v <= 6; v++ {
		if _, err := db.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, v, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrateAccountSendMode(db); err != nil {
		t.Fatalf("模拟 v7 迁移失败: %v", err)
	}

	// 第一次执行全量迁移升级到 v8，第二次执行验证幂等性
	if err := RunMigrations(db); err != nil {
		t.Fatalf("升级到 v8 失败: %v", err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("重复执行 RunMigrations 幂等校验失败: %v", err)
	}
	if !hasMigrationVersion(db, 8) || !hasMigrationVersion(db, 9) {
		t.Fatal("期望 schema_migrations 记录 version=8 与 version=9")
	}

	for _, name := range []string{"mcp_clients", "mcp_send_approvals", "mcp_audit_logs"} {
		var found string
		if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&found); err != nil || found != name {
			t.Fatalf("缺少表 %s: %v", name, err)
		}
	}
	for _, idx := range []string{"idx_mcp_approvals_state_exp", "idx_mcp_audit_created"} {
		var found string
		if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name=?`, idx).Scan(&found); err != nil || found != idx {
			t.Fatalf("缺少索引 %s: %v", idx, err)
		}
	}

	// 验证外键级联删除：删除 mcp_clients 时自动清理关联 mcp_send_approvals
	if _, err := db.Exec(`
		INSERT INTO mcp_clients(id, name, preset, token_prefix, token_hash, scopes_json, created_at, updated_at)
		VALUES ('cli-1', 'Claude Code', 'claude_code', 'om_mcp_1234***abcd', 'hash-unique-1', '["read_meta","send_mail"]', ?, ?)
	`, now, now); err != nil {
		t.Fatalf("写入 mcp_clients 失败: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO mcp_send_approvals(
			id, client_id, client_name, draft_id, account_id, from_email, to_json, subject, body_preview, state, created_at, expires_at
		) VALUES ('apr-1', 'cli-1', 'Claude Code', 'draft-1', 'acc-1', 'a@b.com', '["c@d.com"]', 'Subj', 'Preview', 'pending_approval', ?, ?)
	`, now, now+600000); err != nil {
		t.Fatalf("写入 mcp_send_approvals 失败: %v", err)
	}

	if _, err := db.Exec(`DELETE FROM mcp_clients WHERE id = 'cli-1'`); err != nil {
		t.Fatalf("删除 mcp_clients 失败: %v", err)
	}
	var remaining int
	if err := db.QueryRow(`SELECT COUNT(1) FROM mcp_send_approvals WHERE client_id = 'cli-1'`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("期望级联删除后剩余 0 条审批记录，实际=%d err=%v", remaining, err)
	}
}
