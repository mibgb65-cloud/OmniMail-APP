package mailimport

import (
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mailproto"
)

func TestMailMaster5PartsAndSharedPOPFolder(t *testing.T) {
	sess, ids := clientSession(t)
	root := t.TempDir()
	foxFixture(t, root, "one")
	base := filepath.Join(root, "MailMasterData", "one@example.test_17")
	putClientFile(t, base, "parts/01/257", "embedded")
	putClientFile(t, base, "parts/02/258", "downloaded")
	putClientFile(t, base, "parts/03/259", "bad")
	meta := openCache(t, base, "mail.db", `CREATE TABLE MailMeta(LocalId INTEGER PRIMARY KEY,OrigDate,ReceivedDate,Subject,Froms,Sender,Tos,Ccs,MessageId,Mailbox,Unread,Starred,Deleted,HasAttachments,Bccs,ReplyTos,ReferenceIds,InReplyTos);
 CREATE TABLE Mailbox(Id,DisplayName,Parent,Type);
 INSERT INTO Mailbox VALUES ('a','收件箱','',1),('b','已发送邮件','',3),('k','客户','',0),('c','合同','k',0);
 CREATE TABLE MailAttachment(LocalId,MailId,LocalPath,Name,DispositionFileName,ContentType,Size,TransferEncoding,ContentId,TransferredSize,AttachmentType);
 INSERT INTO MailAttachment VALUES(257,2,'\01\257','image.png','','image/png',12,'base64','img@example.test',12,1),
 (258,2,'\02\258','demo.txt','','text/plain',10,'','',10,0),
 (259,2,'\03\259','partial.txt','','text/plain',92,'','',3,0);`)
	for i, record := range []struct{ msgID, box string }{{"shared@example.test", "c"}, {"sample@odd@example.test", "b"}, {"shared@example.test", "a"}} {
		_, err := meta.Exec(`INSERT INTO MailMeta VALUES(?,1650800000000,0,'主题','["{\"mail\":\"sender@example.test\",\"name\":\"示例\"}"]',NULL,
 '["{\"mail\":\"one@example.test\"}"]',NULL,?,?,1,1,0,?,NULL,'["reply@example.test"]','["ref@example.test"]','["ref@example.test"]')`, i+1, record.msgID, record.box, i == 1)
		if err != nil {
			t.Fatal(err)
		}
	}
	content := openCache(t, base, "content.db", `CREATE TABLE MailContent(LocalId INTEGER PRIMARY KEY,MailId,ContentType,OrigBody,CompressType)`)
	if _, err := content.Exec(`INSERT INTO MailContent VALUES(1,2,1,?,1)`, zipBytes(t, `<html><body>正文<img src="cid:img@example.test"></body></html>`)); err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(nil)
	for i := range 2 {
		j := runAutomatic(t, sess, mgr, root)
		if j.ImportedCount != 3-3*i || j.MissingBodyCount != 1 || j.UnavailableCount != 1 || j.IncompleteCount != 1-i || j.SkippedDuplicate != 3+3*i || j.FailedCount != 0 {
			t.Fatal(j)
		}
	}
	var sha string
	err := sess.DB.QueryRow(`SELECT raw_blob_sha256 FROM messages WHERE account_id=? AND folder='sent' AND is_starred=1 AND is_unread=1 AND rfc_message_id=? AND in_reply_to='ref@example.test'`, ids[0], mailproto.ArchiveMessageID("sample@odd@example.test")).Scan(&sha)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sess.Blobs.GetRawEML(sha)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mailproto.ParseRawMessage(raw)
	if err != nil || len(parsed.To) != 1 || parsed.To[0].Email != "one@example.test" || parsed.Sender.Name != "示例" || len(parsed.ReplyTo) != 1 || parsed.ReplyTo[0].Email != "reply@example.test" || len(parsed.Attachments) != 2 || !strings.Contains(parsed.BodyHTML, "cid:img@example.test") {
		t.Fatal("邮件头、图片或附件还原不完整", err)
	}
	data := map[string]string{}
	for _, att := range parsed.Attachments {
		data[att.Filename] = string(att.Data)
	}
	if data["image.png"] != "embedded" || data["demo.txt"] != "downloaded" {
		t.Fatal(data)
	}
	var path string
	if err = sess.DB.QueryRow(`SELECT f.path FROM pst_folders f JOIN messages m ON m.account_id=f.account_id AND m.folder=f.id WHERE m.account_id=? AND m.rfc_message_id='shared@example.test'`, ids[0]).Scan(&path); err != nil || path != "客户/合同" {
		t.Fatal(path, err)
	}
}

func TestReimportFoxmailWithMailMasterFolderOnly(t *testing.T) {
	sess, _ := clientSession(t)
	root := t.TempDir()
	foxFixture(t, root, "one")
	mgr := NewManager(nil)
	if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 2 {
		t.Fatal(j)
	}
	base := filepath.Join(root, "MailMasterData", "one@example.test_1")
	putClientFile(t, base, "parts/ignore", "none")
	openCache(t, base, "mail.db", `CREATE TABLE MailMeta(LocalId INTEGER PRIMARY KEY,OrigDate,ReceivedDate,Subject,Froms,Sender,Tos,Ccs,MessageId,Mailbox,Unread,Starred,Deleted,HasAttachments);
 CREATE TABLE Mailbox(Id,DisplayName,Parent,Type);
 INSERT INTO Mailbox VALUES ('a','合同','',20);
 INSERT INTO MailMeta VALUES (1,1,0,'主题','','','','','shared@example.test','a',0,0,0,0);`)
	openCache(t, base, "content.db", `CREATE TABLE MailContent(LocalId INTEGER PRIMARY KEY,MailId,ContentType,OrigBody,CompressType)`)
	for i := range 2 {
		job := runAutomatic(t, sess, mgr, root)
		var n int
		err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_folders f ON m.folder=f.id WHERE f.path='合同' AND m.rfc_message_id='shared@example.test'`).Scan(&n)
		if err != nil || n != 1 || job.UpdatedCount != 1-i || job.ImportedCount != 0 {
			t.Fatal("未能从同一邮箱的目录信息恢复归属", n, job.UpdatedCount, job.ImportedCount, err)
		}
	}
}
