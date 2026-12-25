package storage

import (
	"strings"
	"testing"
)

func TestMailCountsBackfillAndRollback(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	rows, err := db.Query("EXPLAIN QUERY PLAN " + folderCountSeed)
	if err != nil {
		t.Fatal(err)
	}
	var plan strings.Builder
	for rows.Next() {
		var id, parent, other int
		var detail string
		if err := rows.Scan(&id, &parent, &other, &detail); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(detail)
	}
	rows.Close()
	if err = rows.Err(); err != nil || !strings.Contains(plan.String(), "USING COVERING INDEX idx_msg_counts_cover") || strings.Contains(plan.String(), "TEMP B-TREE") {
		t.Fatal(plan.String(), err)
	}
	exec := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
          VALUES ('a','A','A','a@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
          INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('th','a','Test',1);
          INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at) VALUES ('1','a','th','inbox',1,1),('2','a','th','inbox',2,2);
          DELETE FROM mail_folder_counts;
          DELETE FROM schema_migrations WHERE version=31;`)
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		var actual int
		for _, q := range []string{`SELECT * FROM mail_folder_counts EXCEPT ` + folderCountSeed, folderCountSeed + ` EXCEPT SELECT * FROM mail_folder_counts`} {
			if err := db.QueryRow("SELECT count(*) FROM (" + q + ")").Scan(&actual); err != nil || actual != 0 {
				t.Fatal(q, actual, err)
			}
		}
	}
	check()
	exec(`UPDATE messages SET is_starred=1,is_unread=0,folder='archive' WHERE id='1';`)
	check()
	exec(`BEGIN; UPDATE messages SET folder='spam'; DELETE FROM messages; ROLLBACK;`)
	check()
	// 早期预览版已登记 v31，但可能没有建表，或在缺触发器期间遗漏了移动、星标等变化。
	const missing = `DROP TRIGGER mail_count_insert; DROP TRIGGER mail_count_delete; DROP TRIGGER mail_count_update; DROP TABLE mail_folder_counts;`
	for _, tc := range []struct {
		damage, versions string
	}{
		{`DROP TRIGGER mail_count_update; UPDATE messages SET folder='sent',is_starred=1 WHERE id='2'`, "45,46"},
		{missing, "45,46"},
		{missing, "45"},
		{missing, "46"},
	} {
		exec(tc.damage)
		exec(`UPDATE schema_migrations SET applied_at=456 WHERE version=46`)
		exec(`DELETE FROM schema_migrations WHERE version IN (` + tc.versions + `)`)
		for range 2 {
			if err := RunMigrations(db); err != nil {
				t.Fatal(err)
			}
			check()
		}
		if tc.versions == "45" {
			var applied int64
			if err := db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE version=46`).Scan(&applied); err != nil || applied != 456 {
				t.Fatalf("单独恢复 v45 时应保留 v46 登记时间，结果 %d，错误 %v", applied, err)
			}
		}
		exec(`UPDATE messages SET is_unread=1-is_unread WHERE id='1'`)
		check()
	}
	// 已经执行过早期 v45 的库，结构齐全且总量正确也可能分错文件夹。
	exec(`DELETE FROM schema_migrations WHERE version=46;
 UPDATE mail_folder_counts SET folder='trash' WHERE folder='sent';
 CREATE TRIGGER interrupt_backfill BEFORE INSERT ON mail_folder_counts
 BEGIN SELECT RAISE(ABORT,'stop backfill'); END;`)
	if err := RunMigrations(db); err == nil || !strings.Contains(err.Error(), "stop backfill") {
		t.Fatalf("应在回填处中断，实际为 %v", err)
	}
	var stale int
	err = db.QueryRow(`SELECT total FROM mail_folder_counts WHERE folder='trash'`).Scan(&stale)
	if err != nil || stale != 1 || hasMigrationVersion(db, folderCountRepairVersion) {
		t.Fatalf("中断后应回滚计数和版本登记，计数 %d，错误 %v", stale, err)
	}
	exec(`DROP TRIGGER interrupt_backfill`)
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	check()
	// 核对一致时只登记版本，避免重写已有计数。
	exec(`DELETE FROM schema_migrations WHERE version=46;
 CREATE TRIGGER forbid_reset BEFORE DELETE ON mail_folder_counts
 BEGIN SELECT RAISE(ABORT,'unexpected reset'); END;`)
	if err := RunMigrations(db); err != nil || !hasMigrationVersion(db, folderCountRepairVersion) {
		t.Fatalf("完整计数应原样保留并登记 v46，错误 %v", err)
	}
	exec(`DROP TRIGGER forbid_reset`)
	exec(`DELETE FROM accounts WHERE id='a'`)
	check()
}
