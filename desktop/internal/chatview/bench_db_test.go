package chatview

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"modernc.org/sqlite"
	"omnimail/internal/mailrepair"
	"omnimail/internal/mailsignal"
	"omnimail/internal/storage"
)

const benchMailCount = 10_000
const benchLongCount = 1500
const benchPeer = "email:active@example.test"
const benchConversationCount = 1199
const benchNow = 10_000

func newChatBenchmarkDB(b *testing.B, withDigests bool) string {
	b.Helper()
	dir := b.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		b.Fatal(err)
	}
	seedChatBenchmark(b, db, withDigests)
	if err := storage.CheckpointAndClose(db); err != nil {
		b.Fatal(err)
	}
	return filepath.Join(dir, "mail.db")
}

func openChatBenchmarkDB(b *testing.B, path string, old bool) (*sql.DB, *atomic.Int64) {
	b.Helper()
	// 旧入口会执行幂等 DDL；新入口启用 query_only，防止把回填算入读基准。
	dsn := path + "?_pragma=cache_size(-16000)"
	if !old {
		dsn += "&_pragma=query_only(1)"
	}
	raw, err := sqlite.NewConnector(dsn)
	if err != nil {
		b.Fatal(err)
	}
	c := &countedConnector{Connector: raw}
	readDB := sql.OpenDB(c)
	readDB.SetMaxOpenConns(1)
	return readDB, &c.count
}

func suspendBenchV16Indexes(b *testing.B, path string) func() {
	b.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close() })
	var definitions []string
	for _, name := range []string{"idx_msg_chat_recent", "idx_msg_counts_cover", "idx_msg_mb_recent"} {
		var ddl string
		if err := db.QueryRow(`SELECT sql FROM sqlite_schema WHERE type='index' AND name=?`, name).Scan(&ddl); err != nil {
			b.Fatal(err)
		}
		if _, err := db.Exec(`DROP INDEX ` + name); err != nil {
			b.Fatal(err)
		}
		definitions = append(definitions, ddl)
	}
	// 在同一个物理文件上恢复新索引；重建和缓存预热均不计时。
	return func() {
		for _, ddl := range definitions {
			if _, err := db.Exec(ddl); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func seedChatBenchmark(b *testing.B, db *sql.DB, withDigests bool) {
	b.Helper()
	tx, err := db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	defer tx.Rollback()
	benchExec(b, tx, `INSERT INTO mail_repair_history(version,applied_at) VALUES (?,1)`, mailrepair.MigrationVersion)
	for i := range 30 {
		id := fmt.Sprintf("acc-%02d", i)
		benchExec(b, tx, `INSERT INTO accounts
			(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
			VALUES (?,?,?,?,'imap','IMAP','password','imap.example.test',993,'tls','smtp.example.test',465,'tls',1)`,
			id, id, id, id+"@example.test")
		benchExec(b, tx, `INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES (?,?,?,1)`, "active-"+id, id, "Delivery planning")
		benchExec(b, tx, `INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES (?,?,?,1)`, "other-"+id, id, "Inbox updates")
		benchExec(b, tx, `INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,total_count,updated_at) VALUES (?,?, 'INBOX','inbox',400,1)`, id+":INBOX", id)
	}
	insert, err := tx.Prepare(`INSERT INTO messages
		(id,account_id,thread_id,remote_mailbox_id,rfc_message_id,folder,sender_email,to_json,cc_json,subject,snippet,body_text,body_html_sanitized,raw_headers,sent_at,received_at,is_unread,is_starred,has_attachments)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		b.Fatal(err)
	}
	defer insert.Close()
	digests, err := tx.Prepare(`INSERT INTO message_chat_digest(message_id,is_automated,chat_preview,rich_layout,digest_ver) VALUES (?,?,?,?,?)`)
	if err != nil {
		b.Fatal(err)
	}
	defer digests.Close()
	fragment := `<tr><td class="summary"><a href="https://example.test/plan">Review delivery dates and check invoice</a></td></tr>`
	prefix := `<html><body><table>`
	suffix := `</table></body></html>`
	bodySize := 64*1024 - len(prefix) - len(suffix)
	longHTML := prefix + strings.Repeat(fragment, bodySize/len(fragment)) + strings.Repeat(" ", bodySize%len(fragment)) + suffix
	for i := range benchMailCount {
		id, acc := fmt.Sprintf("mail-%05d", i), fmt.Sprintf("acc-%02d", i%30)
		sender, cc, thread := fmt.Sprintf("peer-%02d@example.test", i%83), "[]", "other-"+acc
		automated := i%7 == 0
		switch {
		case i%100 < 12:
			sender, thread, automated = "active@example.test", "active-"+acc, false
		case automated:
			sender = "newsletter@example.test"
		case i%3 == 0:
			cc = `[{"email":"collab@example.test","name":"Collaborator"}]`
		}
		folder := "inbox"
		if i%23 == 0 {
			folder = "archive"
		}
		rfcID := id + "@example.test"
		unread := i%2 == 0
		switch i {
		case 9801, 9901:
			sender, folder, unread = acc+"@example.test", "outbox", false
		case 9600:
			folder = "inbox"
		case 9900:
			folder, rfcID = "archive", "mail-09600@example.test"
		}
		toEmail := acc + "@example.test"
		if folder == "outbox" {
			toEmail = "active@example.test"
			benchExec(b, tx, `INSERT INTO outbox_jobs(id,account_id,message_id,raw_mime_sha256,state,not_before_at,created_at,updated_at)
				VALUES (?,?,?,'fixture','queued',1,1,1)`, "job-"+id, acc, id)
		}
		header := "From: " + sender + "\r\n"
		if automated {
			header += "List-ID: updates.example.test\r\n"
		}
		text := "有一项交付日期需要确认。\n\n> 这是较早的邮件引用。"
		html := "<p>有一项交付日期需要确认。</p>"
		rich := i >= benchMailCount-benchLongCount
		if rich {
			html = longHTML
		}
		hasAttachment := i%8 == 0
		const snippet = "有一项交付日期需要确认。"
		if _, err := insert.Exec(id, acc, thread, acc+":INBOX", rfcID, folder, sender,
			`[{"email":"`+toEmail+`"}]`, cc, "Delivery planning", snippet,
			text, html, header, int64(i+1), int64(i+1), unread, i%13 == 0, hasAttachment); err != nil {
			b.Fatal(err)
		}
		if withDigests {
			d := mailsignal.ComputeDigest(sender, snippet, header, text, html)
			if _, err := digests.Exec(id, d.IsAutomated, d.ChatPreview, d.RichLayout, mailsignal.DigestVersion); err != nil {
				b.Fatal(err)
			}
		}
		if hasAttachment {
			benchExec(b, tx, `INSERT INTO attachments(id,message_id,filename,ext,mime_type,size_bytes,kind,is_inline,status)
				VALUES (?,?,?,'pdf','application/pdf',65536,'pdf',0,'ready')`, "att-"+id, id, id+".pdf")
		}
	}
	benchExec(b, tx, `INSERT INTO drafts(id,account_id,updated_at) VALUES ('fixture-draft','acc-00',1)`)
	benchExec(b, tx, `UPDATE messages SET folder='trash',is_starred=1 WHERE id='mail-00093'`)
	benchExec(b, tx, `UPDATE messages SET folder='spam',is_starred=1 WHERE id='mail-00094'`)
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
}

func benchExec(b *testing.B, tx *sql.Tx, query string, args ...any) {
	b.Helper()
	if _, err := tx.Exec(query, args...); err != nil {
		b.Fatal(err)
	}
}
