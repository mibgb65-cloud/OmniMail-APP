package storage

import (
	"bytes"
	"testing"
)

func TestV25SpaceUpgradesThroughV36AndV37(t *testing.T) {
	dir := t.TempDir()
	db := openLegacyDB(t, dir, 25)
	if !legacyHasColumn(t, db, "calendar_events", "completed_at") || !legacyTableExists(t, db, "contact_groups") {
		t.Fatal("v25 起点缺少 v24/v25 结构")
	}
	for _, table := range []string{"agent_automations", "imap_folders", "smart_filing", "enterprise_directory", "mail_folder_counts", "pst_folders", "contact_sync"} {
		if legacyTableExists(t, db, table) {
			t.Fatalf("v25 起点包含后续表 %s", table)
		}
	}
	if legacyHasColumn(t, db, "agent_sessions", "archived") || legacyHasColumn(t, db, "calendar_events", "schedule_json") {
		t.Fatal("v25 起点包含 v26/v32 列")
	}
	long := seedLegacyGroups(t, db)
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if !hasMigrationVersion(db, 36) || !hasMigrationVersion(db, contactGroupsNormalizeVersion) ||
		!hasMigrationVersion(db, contactAliasesIdentityVersion) {
		t.Fatal("v36、v37 或 v38 未执行")
	}
	assertLegacyGroupsNormalized(t, db, long)
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND name LIKE 'contact_sync_%'`).Scan(&count); err != nil || count == 0 {
		t.Fatalf("v36 同步触发器缺失：%d %v", count, err)
	}
	for _, table := range []string{"agent_automations", "imap_folders", "smart_filing", "enterprise_directory", "mail_folder_counts", "pst_folders", "contact_sync"} {
		if !legacyTableExists(t, db, table) {
			t.Fatalf("升级后缺少表 %s", table)
		}
	}
	if err := CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	assertLegacyGroupsNormalized(t, db, long)
}

func TestV36SpaceWithSyncStateUpgradesToV37AndReopens(t *testing.T) {
	dir := t.TempDir()
	db := openLegacyDB(t, dir, 36)
	if !hasMigrationVersion(db, 36) || hasMigrationVersion(db, contactGroupsNormalizeVersion) {
		t.Fatal("v36 起点版本状态错误")
	}
	if !legacyTableExists(t, db, "contact_sync") || !legacyTableExists(t, db, "enterprise_directory") {
		t.Fatal("v36 起点缺少同步或企业目录结构")
	}
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
		imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
		'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`); err != nil {
		t.Fatal(err)
	}
	long := seedLegacyGroups(t, db)
	state := []byte(`{"Cloud":{"People":{},"Groups":{"Team":true},"Removed":{},"RemovedGroups":{}},"Applied":{},"LastID":"x"}`)
	pending := []byte{1, 2, 3, 4}
	if _, err := db.Exec(`INSERT INTO contact_sync(slot,account_id,mailbox,generation,validity,last_uid,last_success,dirty,state,pending)
		VALUES (1,'a','a@example.test','gen-1',7,42,99,0,?,?)`, state, pending); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO enterprise_directory(account_id,revision,updated_at) VALUES ('a',3,123)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO enterprise_members(account_id,email,name,department,title,mobile,phone,fax,pinyin,aliases)
		VALUES ('a','cache@example.test','缓存成员','部门','职位','','','','huancun','')`); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if !hasMigrationVersion(db, contactGroupsNormalizeVersion) || !hasMigrationVersion(db, contactAliasesIdentityVersion) {
		t.Fatal("v37 或 v38 未执行")
	}
	assertLegacyGroupsNormalized(t, db, long)
	checkSync := func() {
		t.Helper()
		var account, mailbox, generation string
		var validity, uid, lastSuccess, dirty int
		var gotState, gotPending []byte
		err := db.QueryRow(`SELECT account_id,mailbox,generation,validity,last_uid,last_success,dirty,state,pending
			FROM contact_sync WHERE slot=1`).Scan(&account, &mailbox, &generation, &validity, &uid, &lastSuccess, &dirty, &gotState, &gotPending)
		if err != nil || account != "a" || mailbox != "a@example.test" || generation != "gen-1" ||
			validity != 7 || uid != 42 || lastSuccess != 99 || !bytes.Equal(gotState, state) || !bytes.Equal(gotPending, pending) {
			t.Fatalf("同步游标或待确认批次丢失：%v", err)
		}
		if dirty != 1 {
			t.Fatal("规范化分组后未标记待同步")
		}
		var revision, updatedAt int64
		var name string
		var source string
		if err := db.QueryRow(`SELECT revision,updated_at,source_url FROM enterprise_directory WHERE account_id='a'`).
			Scan(&revision, &updatedAt, &source); err != nil || revision != 3 || updatedAt != 123 || source != "" {
			t.Fatalf("企业目录缓存版本丢失：%v", err)
		}
		if err := db.QueryRow(`SELECT name FROM enterprise_members WHERE account_id='a' AND email='cache@example.test'`).Scan(&name); err != nil || name != "缓存成员" {
			t.Fatalf("企业目录缓存成员丢失：%v", err)
		}
	}
	checkSync()
	var appliedAt int64
	if err := db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE version=?`, contactGroupsNormalizeVersion).Scan(&appliedAt); err != nil {
		t.Fatal(err)
	}
	if err := CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	assertLegacyGroupsNormalized(t, db, long)
	checkSync()
	var after int64
	if err := db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE version=?`, contactGroupsNormalizeVersion).Scan(&after); err != nil || after != appliedAt {
		t.Fatalf("重开重复执行 v37：%d %d %v", appliedAt, after, err)
	}
	if _, err := db.Exec(`DELETE FROM accounts WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := db.QueryRow(`SELECT count(*) FROM contact_sync`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("账户删除后同步状态残留：%d %v", remaining, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM enterprise_members`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("账户删除后企业目录残留：%d %v", remaining, err)
	}
	assertIntegrity(t, db)
}
