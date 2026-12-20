package storage

import (
	"strings"
	"testing"

	"omnimail/internal/contacts/backup"
)

func TestV38LegacyNulAliasesUpgradeSchemaAndTriggers(t *testing.T) {
	dir := t.TempDir()
	db := openLegacyDB(t, dir, 36)
	var oldSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='contact_aliases'`).Scan(&oldSQL); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToUpper(oldSQL), "NOCASE") {
		t.Fatalf("v36 起点应为 NOCASE 别名表：%s", oldSQL)
	}
	for _, row := range []struct{ id, email string }{
		{"nul-a", "x\x00a@example.test"},
		{"nul-b", "x\x00b@example.test"},
		{"normal", "normal@example.test"},
	} {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,updated_at) VALUES (?,?,?,1)`, row.id, row.id, row.email); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range []struct{ email, owner string }{
		{"Alias\x00A@Example.test", "nul-a"},
		{"Alt@Example.test", "normal"},
	} {
		if _, err := db.Exec(`INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)`, row.email, row.owner); err != nil {
			t.Fatal(err)
		}
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("v36 旧别名表升级 v38 失败：%v", err)
	}
	if !hasMigrationVersion(db, contactAliasesIdentityVersion) {
		t.Fatal("缺少 v38 迁移记录")
	}
	var newSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='contact_aliases'`).Scan(&newSQL); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToUpper(newSQL), "NOCASE") {
		t.Fatalf("v38 后别名表仍使用 NOCASE：%s", newSQL)
	}
	var owner string
	if err := db.QueryRow(`SELECT contact_id FROM contact_aliases WHERE email=?`, "alias\x00a@example.test").Scan(&owner); err != nil || owner != "nul-a" {
		t.Fatalf("旧 NUL 别名未规范化保留：%q %v", owner, err)
	}
	if err := db.QueryRow(`SELECT contact_id FROM contact_aliases WHERE email=?`, "alt@example.test").Scan(&owner); err != nil || owner != "normal" {
		t.Fatalf("旧普通别名未规范化保留：%q %v", owner, err)
	}
	if _, err := db.Exec(`INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)`, "alias\x00b@example.test", "nul-b"); err != nil {
		t.Fatalf("v38 后无法保存不同 NUL 前缀别名：%v", err)
	}
	var triggerCount int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND name LIKE 'contact_sync_contact_aliases_%'`).Scan(&triggerCount); err != nil || triggerCount != 3 {
		t.Fatalf("v38 后别名同步触发器缺失：%d %v", triggerCount, err)
	}
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO contact_sync(slot,account_id,mailbox,generation,validity,last_uid,last_success,dirty)
		VALUES (1,'a','a@example.test','gen-1',7,42,99,0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)`, "trigger@example.test", "normal"); err != nil {
		t.Fatal(err)
	}
	var dirty int
	if err := db.QueryRow(`SELECT dirty FROM contact_sync WHERE slot=1`).Scan(&dirty); err != nil || dirty != 1 {
		t.Fatalf("别名变更未触发待同步标记：%d %v", dirty, err)
	}
	assertIntegrity(t, db)
}

func TestV36NulAddressesUpgradeBackupRestore(t *testing.T) {
	dir := t.TempDir()
	db := openLegacyDB(t, dir, 36)
	emails := []string{"x\x00a@example.test", "x\x00b@example.test", "normal@example.test"}
	for i, email := range emails {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,note,groups_json,updated_at) VALUES (?,?,?,?,'[]',1)`,
			"legacy-"+string(rune('a'+i)), "Person", email, "note-"+string(rune('a'+i))); err != nil {
			t.Fatal(err)
		}
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("v36 旧库升级 v38 失败：%v", err)
	}
	data, summary, err := backup.Export(t.Context(), db, "test-passphrase")
	if err != nil || summary.Contacts != 3 {
		t.Fatalf("含 NUL 邮箱旧库导出失败：%+v %v", summary, err)
	}
	target, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(target)
	result, err := backup.Restore(t.Context(), target, "test-passphrase", data)
	if err != nil || result.Added != 3 {
		t.Fatalf("全本恢复误合并 NUL 邮箱联系人：%+v %v", result, err)
	}
	rows, err := target.Query(`SELECT email FROM contacts`)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			t.Fatal(err)
		}
		got[email] = true
	}
	rows.Close()
	if len(got) != 3 {
		t.Fatalf("恢复后联系人数量错误：%v", got)
	}
	for _, email := range emails {
		if !got[email] {
			t.Fatalf("恢复丢失地址 %q：%v", email, got)
		}
	}
	assertIntegrity(t, target)
}
