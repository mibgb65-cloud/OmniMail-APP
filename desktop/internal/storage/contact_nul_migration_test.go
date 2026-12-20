package storage

import (
	"testing"

	"omnimail/internal/contacts/backup"
)

func TestV36LegacyNulNoteUpgradesAndBacksUp(t *testing.T) {
	dir := t.TempDir()
	db := openLegacyDB(t, dir, 36)
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct{ id, name, email, note string }{
		{"nul", "Nul", "nul@example.test", "one\x00two"},
		{"normal", "Normal", "normal@example.test", "normal note"},
	} {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,note,groups_json,updated_at)
			VALUES (?,?,?,?,'[]',1)`, row.id, row.name, row.email, row.note); err != nil {
			t.Fatal(err)
		}
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("v36 旧库升级 v37 失败：%v", err)
	}
	if !hasMigrationVersion(db, contactGroupsNormalizeVersion) || !hasMigrationVersion(db, contactAliasesIdentityVersion) {
		t.Fatal("缺少 v37 或 v38 迁移记录")
	}
	var note, normal string
	if err := db.QueryRow(`SELECT note FROM contacts WHERE email='nul@example.test'`).Scan(&note); err != nil || note != "one\x00two" {
		t.Fatalf("旧 NUL 备注在升级后丢失：%q %v", note, err)
	}
	if err := db.QueryRow(`SELECT note FROM contacts WHERE email='normal@example.test'`).Scan(&normal); err != nil || normal != "normal note" {
		t.Fatalf("正常联系人受影响：%q %v", normal, err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM contacts`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("升级后联系人数量错误：%d %v", count, err)
	}
	data, summary, err := backup.Export(t.Context(), db, "test-passphrase")
	if err != nil || summary.Contacts != 2 || len(data) == 0 {
		t.Fatalf("旧 NUL 备注升级后备份失败：%+v %v", summary, err)
	}
	assertIntegrity(t, db)
}
