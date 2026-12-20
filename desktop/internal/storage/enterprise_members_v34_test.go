package storage

import "testing"

func TestEnterpriseMembersAliasesMigration(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`DROP TABLE enterprise_members`,
		`CREATE TABLE enterprise_members (
			account_id TEXT NOT NULL REFERENCES enterprise_directory(account_id) ON DELETE CASCADE,
			email TEXT NOT NULL, name TEXT NOT NULL, department TEXT NOT NULL, title TEXT NOT NULL,
			mobile TEXT NOT NULL, phone TEXT NOT NULL, fax TEXT NOT NULL, pinyin TEXT NOT NULL,
			PRIMARY KEY (account_id, email)
		) WITHOUT ROWID`,
		`DELETE FROM schema_migrations WHERE version=34`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	_ = CheckpointAndClose(db)
	db, err = OpenProfileDB(dir)
	if err != nil {
		t.Fatalf("旧目录补列失败：%v", err)
	}
	defer CheckpointAndClose(db)
	var has int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('enterprise_members') WHERE name='aliases'`).Scan(&has); err != nil || has != 1 {
		t.Fatalf("缺少 aliases 列：%v, %d", err, has)
	}
	var version int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version=34`).Scan(&version); err != nil || version != 1 {
		t.Fatalf("未记录 v34 迁移：%v, %d", err, version)
	}
}
