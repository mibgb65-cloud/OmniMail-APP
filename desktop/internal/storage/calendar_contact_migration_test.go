package storage

import (
	"database/sql"
	"slices"
	"testing"
)

func TestV23ToLatestMigrationAndReopen(t *testing.T) {
	dir := t.TempDir()
	db := openLegacyDB(t, dir, 23)
	if legacyHasColumn(t, db, "calendar_events", "completed_at") ||
		legacyTableExists(t, db, "contact_groups") ||
		legacyTableExists(t, db, "contact_sync") ||
		legacyTableExists(t, db, "enterprise_directory") {
		t.Fatal("v23 起点包含后续版本结构")
	}
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at) VALUES ('c1','旧联系人','old@example.test','["核心项目组","旧分组"]',1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO calendar_events(uid,account_id,title,start_at,end_at) VALUES ('e1','a','旧日程',1,2)`); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	assertV23Upgraded(t, db)
	if err := CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	assertV23Upgraded(t, db)
}

func assertV23Upgraded(t *testing.T, db *sql.DB) {
	t.Helper()
	if !hasMigrationVersion(db, 24) || !hasMigrationVersion(db, 25) ||
		!hasMigrationVersion(db, 36) || !hasMigrationVersion(db, contactGroupsNormalizeVersion) ||
		!hasMigrationVersion(db, contactAliasesIdentityVersion) {
		t.Fatal("缺少 v24、v25、v36、v37 或 v38 迁移记录")
	}
	var maxVersion int
	if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&maxVersion); err != nil || maxVersion != agentTurnAttachmentsVersion {
		t.Fatalf("升级后最大版本错误：%d %v", maxVersion, err)
	}
	var completed int64
	if err := db.QueryRow(`SELECT completed_at FROM calendar_events WHERE uid='e1'`).Scan(&completed); err != nil || completed != 0 {
		t.Fatalf("completed_at 默认值错误：%d %v", completed, err)
	}
	rows, err := db.Query(`SELECT name FROM contact_groups ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	rows.Close()
	for _, want := range []string{"核心项目组", "旧分组"} {
		if !slices.Contains(names, want) {
			t.Fatalf("分组 %q 未迁移：%v", want, names)
		}
	}
	var raw string
	if err := db.QueryRow(`SELECT groups_json FROM contacts WHERE id='c1'`).Scan(&raw); err != nil || raw != `["核心项目组","旧分组"]` {
		t.Fatalf("旧分组数据被改写：%q %v", raw, err)
	}
	for _, table := range []string{"contact_sync", "enterprise_directory", "agent_automations", "mail_folder_counts", "sender_groups"} {
		if !legacyTableExists(t, db, table) {
			t.Fatalf("升级后缺少表 %s", table)
		}
	}
	assertIntegrity(t, db)
}

func assertIntegrity(t *testing.T, db *sql.DB) {
	t.Helper()
	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("存在外键约束问题")
	}
	var result string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&result); err != nil || result != "ok" {
		t.Fatalf("完整性检查失败：%q %v", result, err)
	}
}
