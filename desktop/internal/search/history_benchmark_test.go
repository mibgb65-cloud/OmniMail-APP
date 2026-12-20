package search

import (
	"database/sql"
	"testing"
	"time"

	"omnimail/internal/mailrepair"
	"omnimail/internal/storage"
)

// 手动运行基准。正文和全文索引实际写入临时库，邮件大小列模拟归档原件的总量。
func BenchmarkMailHistory(b *testing.B) {
	db, err := storage.OpenProfileDB(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	seedHistory(b, db)
	b.Run("folder-counts", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			counts, err := GetFolderCounts(db, "")
			if err != nil || counts.Totals["inbox"] != 200000 || counts.Counts["inbox"] != 66666 {
				b.Fatal(counts, err)
			}
		}
	})
	for _, sample := range []struct {
		name string
		q    MailSearchQuery
	}{
		{"inbox", MailSearchQuery{Folder: "inbox"}},
		{"old-page", MailSearchQuery{Folder: "inbox", Cursor: "1000100000000:m10000"}},
		{"account", MailSearchQuery{Folder: "inbox", AccountIDs: []string{"a"}, Cursor: "1000100000000:m10000"}},
		{"full-text", MailSearchQuery{Keyword: "catalogue"}},
		{"short-text", MailSearchQuery{Keyword: "报价"}},
		{"short-page", MailSearchQuery{Keyword: "报价", Cursor: "1001000000000:m100000"}},
	} {
		b.Run(sample.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				result, err := ListMessages(db, sample.q, true)
				if err != nil || len(result.Items) != 50 || result.TotalCount < 50 {
					b.Fatal(err, result.TotalCount)
				}
			}
		})
	}
	b.Run("detail", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := GetMessageItem(db, "m10000", true, true); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func seedHistory(b *testing.B, db *sql.DB) {
	b.Helper()
	start := time.Now()
	_, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','A','A','a@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,history_exhausted,total_count,updated_at)
 VALUES ('a:INBOX','a','INBOX','inbox',1,200000,1);
 WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<100000)
 INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) SELECT 't'||i,'a','Test','Test',1000000000000+i*10000 FROM n;
 WITH RECURSIVE n(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM n WHERE i<200000)
 INSERT INTO messages(id,thread_id,account_id,remote_mailbox_id,remote_uid,folder,sender_email,subject,body_text,sent_at,received_at,is_unread,size_bytes)
 SELECT 'm'||i,'t'||((i+1)/2),'a','a:INBOX',i,'inbox','hello@example.test','Test '||i,
 CASE WHEN i%1000=0 THEN '报价 catalogue' ELSE 'History sample' END,1000000000000+i*10000,1000000000000+i*10000,i%3=0,524288 FROM n;
 INSERT INTO messages_fts(message_id,subject,sender_email,body_text) SELECT id,subject,sender_email,body_text FROM messages;`)
	if err != nil {
		b.Fatal(err)
	}
	if _, err = db.Exec("INSERT OR IGNORE INTO mail_repair_history(version,applied_at) VALUES(?,1)", mailrepair.MigrationVersion); err != nil {
		b.Fatal(err)
	}
	var size int64
	if err = db.QueryRow("SELECT sum(size_bytes) FROM messages").Scan(&size); err != nil {
		b.Fatal(err)
	}
	b.Logf("seeded %.2f GiB in %s", float64(size)/(1<<30), time.Since(start))
}
