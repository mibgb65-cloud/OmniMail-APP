package mailimport

import (
	"bytes"
	"compress/zlib"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mailimport/clients"
	"omnimail/internal/mailproto"
)

func openCache(t *testing.T, base, name, schema string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(base, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err = db.Exec("PRAGMA journal_mode=WAL;" + schema); err != nil {
		t.Fatal(err)
	}
	return db
}

func zipBytes(t *testing.T, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestMailMasterCacheAndBoundary(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "MailMasterData", "one@example.test_32")
	putClientFile(t, base, "Attachments/1/demo.txt", "data")
	putClientFile(t, base, "Attachments/1/ignored.eml", "skip")
	meta := openCache(t, base, "mail.db", `CREATE TABLE MailMeta(LocalId INTEGER PRIMARY KEY,OrigDate,ReceivedDate,Subject,Froms,Sender,Tos,Ccs,MessageId,Mailbox,Unread,Starred,Deleted,HasAttachments);
 CREATE TABLE Mailbox(Id,DisplayName);
 INSERT INTO Mailbox VALUES('folder','项目');
 CREATE TABLE MailAttachment(LocalId,MailId,LocalPath,Name,DispositionFileName,ContentType,Size);
 INSERT INTO MailAttachment VALUES(1,1,'Attachments/1/demo.txt','demo.txt','','text/plain',4),(2,4,'../../outside','other','','text/plain',4);`)
	body := openCache(t, base, "content.db", `CREATE TABLE MailContent(LocalId INTEGER PRIMARY KEY,MailId,ContentType,OrigBody,CompressType,Charset)`)
	for id := 1; id <= 5; id++ {
		_, err := meta.Exec(`INSERT INTO MailMeta VALUES(?,1650800000000,0,'主题','[{"mail":"sender@example.test","name":"发件人"}]',NULL,'["one@example.test"]',NULL,?,'folder',1,1,?,?)`, id, map[int]string{1: "<first@example.test>"}[id], id == 2, id == 1 || id == 4)
		if err != nil {
			t.Fatal(err)
		}
		if id == 3 {
			continue
		}
		_, err = body.Exec(`INSERT INTO MailContent VALUES(?,?,1,?,1,'UTF-8')`, id, id, zipBytes(t, "<html><body>正文</body></html>"))
		if err != nil {
			t.Fatal(err)
		}
	}
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	for i := range 2 {
		preview, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
		if err != nil || len(preview.Sources) != 1 {
			t.Fatal(preview, err)
		}
		src := preview.Sources[0]
		if src.Client != "NetEase MailMaster" || src.Email != "one@example.test" || src.TotalFiles != 1 {
			t.Fatal(src)
		}
		_, err = mgr.StartClients(sess, ClientRequest{preview.ID, []ClientSelection{{SourceID: src.ID, AccountID: ids[0]}}})
		if err != nil {
			t.Fatal(err)
		}
		res := waitForClientJob(t, mgr)
		if res.Status != StatusCompleted || res.ImportedCount != 2-2*i || res.SkippedDuplicate != 2*i || res.FailedCount != 1 || res.MissingBodyCount != 1 || res.Sources[0].MissingBody != 1 || res.ExcludedCount != 1 || res.TotalBytes != res.ProcessedBytes {
			t.Fatalf("缓存还原错误 %+v", res)
		}
		for _, failure := range res.Failures {
			if !strings.Contains(failure.Reason, "附件") {
				t.Fatal("缺少缓存失败说明", failure.Reason)
			}
		}
	}
	var sha string
	err := sess.DB.QueryRow(`SELECT m.raw_blob_sha256 FROM messages m JOIN pst_folders f ON f.id=m.folder WHERE m.account_id=? AND is_unread=1 AND is_starred=1 AND f.path='项目' AND has_attachments=1 AND sender_email='sender@example.test'`, ids[0]).Scan(&sha)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sess.Blobs.GetRawEML(sha)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mailproto.ParseRawMessage(raw)
	if err != nil || msg.Subject != "主题" || len(msg.Attachments) != 1 || string(msg.Attachments[0].Data) != "data" || !bytes.Contains([]byte(msg.BodyHTML), []byte("正文")) {
		t.Fatal("邮件还原错误", err)
	}
}

func TestFoxmailMessageCache(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "Foxmail 7.2", "Storage", "one@example.test")
	first := string(makeTestEML("<msg-1@example.test>", "a@example.test", "b@example.test", "test", "", "body"))
	second := string(makeTestEML("<msg-2@example.test>", "a@example.test", "b@example.test", "test", "", "body"))
	putClientFile(t, base, "Mails/0/1/32", string(make([]byte, 512))+first)
	putClientFile(t, base, "Mails/1/1/33", string(make([]byte, 512))+string(zipBytes(t, second)))
	putClientFile(t, base, "Mails/2/1/34", string(make([]byte, 1024)))
	putClientFile(t, base, "Mime/32.eml", first)
	putClientFile(t, base, "Attachments/secret.eml", second)
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) != 1 || p.Sources[0].TotalFiles != 4 {
		t.Fatal(err, p)
	}
	_, err = mgr.StartClients(sess, ClientRequest{p.ID, []ClientSelection{{SourceID: p.Sources[0].ID, AccountID: ids[0]}}})
	if err != nil {
		t.Fatal(err)
	}
	result := waitForClientJob(t, mgr)
	if result.ImportedCount != 2 || result.SkippedDuplicate != 1 || result.FailedCount != 0 || result.UnavailableCount != 1 || result.ProcessedFiles != 4 {
		t.Fatalf("Foxmail 缓存错误 %+v", result)
	}
	if len(result.Failures) != 0 || result.Sources[0].Unavailable != 1 {
		t.Fatal("未能按来源汇总不可读的邮件", result.Sources)
	}
}

func TestOSTToLocalAccount(t *testing.T) {
	path := os.Getenv("OMNIMAIL_OST_SAMPLE")
	if path == "" {
		t.Skip("未提供 OST 样例")
	}
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: path}})
	if err != nil || len(p.Sources) != 1 || p.Sources[0].Format != "OST" {
		t.Fatal(err, p)
	}
	_, err = mgr.StartClients(sess, ClientRequest{p.ID, []ClientSelection{{SourceID: p.Sources[0].ID, AccountID: ids[0]}}})
	if err != nil {
		t.Fatal(err)
	}
	result := waitForClientJob(t, mgr)
	if result.ImportedCount+result.SkippedDuplicate != 3 || result.FailedCount != 0 || result.PSTFolders < 2 || result.UploadRequested {
		t.Fatalf("OST 导入错误 %d %d %d", result.ImportedCount, result.FailedCount, result.PSTFolders)
	}
	var n int
	err = sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id WHERE p.folder_id=m.folder AND m.account_id=? AND m.remote_uid=0`, ids[0]).Scan(&n)
	if err != nil || n != result.ImportedCount {
		t.Fatal("本地文件夹不完整", err)
	}
}
