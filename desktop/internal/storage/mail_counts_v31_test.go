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
	exec(`DELETE FROM accounts WHERE id='a'`)
	check()
}
