package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMcpAccessMigrationPreservesLegacyTransportAndAccountScope(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "mail.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, stmt := range []string{
		`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL)`,
		`CREATE TABLE mcp_clients(id TEXT PRIMARY KEY, scopes_json TEXT, allowed_account_ids_json TEXT)`,
		`INSERT INTO mcp_clients VALUES
		  ('old-all','["read_meta","send_mail"]','[]'),
		  ('old-single','["read_meta"]','["acc-work"]'),
		  ('broken','["read_meta"]','null')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrateMcpAccess(db); err != nil {
		t.Fatal(err)
	}
	if !hasMigrationVersion(db, mcpAccessMigrationVersion) {
		t.Fatal("缺少迁移记录")
	}
	for _, test := range []struct {
		id, scopes string
		all        bool
	}{
		{"old-all", `["read_meta","send_mail","read_folders","read_contacts"]`, true},
		{"old-single", `["read_meta","read_folders"]`, false},
		{"broken", `["read_meta","read_folders"]`, false},
	} {
		var transport, scopes string
		var all bool
		err := db.QueryRow(`SELECT transport, scopes_json, all_accounts FROM mcp_clients WHERE id=?`, test.id).
			Scan(&transport, &scopes, &all)
		if err != nil || transport != "mcp" || scopes != test.scopes || all != test.all {
			t.Fatalf("密钥 %s 迁移结果异常: %s %s %v (%v)", test.id, transport, scopes, all, err)
		}
	}
}
