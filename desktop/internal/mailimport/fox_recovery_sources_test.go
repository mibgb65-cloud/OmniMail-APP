package mailimport

import (
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mailproto"
)

func TestFoxmailRecoveryCorrectsEarlierSource(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	raw := foxOriginal(false)
	data, err := mailproto.ParseRawMessage([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "MailMasterData", "test@example.test_1")
	putClientFile(t, base, "parts/ignore", "none")
	meta := openCache(t, base, "mail.db", `CREATE TABLE MailMeta(LocalId INTEGER PRIMARY KEY,OrigDate,ReceivedDate,Subject,Froms,Sender,Tos,Ccs,MessageId,Mailbox,Unread,Starred,Deleted,HasAttachments);
 CREATE TABLE Mailbox(Id,DisplayName,Parent,Type); INSERT INTO Mailbox VALUES ('a','收件箱','',1);`)
	for i, mid := range []string{"shared", "missing", "separate"} {
		if _, err = meta.Exec(`INSERT INTO MailMeta VALUES(?,?,0,'主题','sender@example.test','','test@example.test','',?,'a',1,0,0,1)`, i+1, data.SentAt.UnixMilli(), mid+"@example.test"); err != nil {
			t.Fatal(err)
		}
	}
	openCache(t, base, "content.db", `CREATE TABLE MailContent(LocalId INTEGER PRIMARY KEY,MailId,ContentType,OrigBody,CompressType);
 INSERT INTO MailContent VALUES(1,1,0,'test正文',0),(2,3,0,'另一封',0);`)
	appendFox(t, user, "INBOX", raw)
	appendFox(t, user, "INBOX", foxOriginal(true))
	job := runAutomatic(t, sess, mgr, root)
	if job.ImportedCount != 4 || job.UpdatedCount != 1 || job.RecoveredCount != 2 || job.IncompleteCount != 1 || job.MissingBodyCount != 0 || job.SkippedDuplicate != 2 {
		t.Fatal(job)
	}
	for _, row := range job.Sources {
		if row.Client == "Foxmail" && (row.Recovered != 2 || row.Incomplete != 0 || row.MissingBody != 0) {
			t.Fatal(row)
		}
		if row.Client == "NetEase MailMaster" && (row.Incomplete != 1 || row.MissingBody != 0) {
			t.Fatal(row)
		}
	}
}

func TestFoxmailRecoveryFromLegacyArchive(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	if j := runAutomatic(t, sess, mgr, root); j.IncompleteCount != 1 || j.MissingBodyCount != 1 {
		t.Fatal(j)
	}
	if _, err := sess.DB.Exec(`DELETE FROM pst_messages;UPDATE messages SET folder='archive'`); err != nil {
		t.Fatal(err)
	}
	appendFox(t, user, "INBOX", foxOriginal(false))
	j := runAutomatic(t, sess, mgr, root)
	if j.UpdatedCount != 2 || j.ImportedCount != 0 || j.IncompleteCount+j.TextOnlyCount != 0 || j.RecoveredCount != 1 || j.MissingBodyCount != 1 {
		t.Fatal(j)
	}
	var count int
	if err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN attachments a ON m.id=a.message_id WHERE m.remote_uid>0 AND m.folder='inbox' AND a.status='ready'`).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}

func TestFoxmailRecoveryResolvesUnlabelledSubfolder(t *testing.T) {
	for _, wrongUID := range []bool{false, true} {
		sess, user := imapImportSession(t)
		root, mgr := t.TempDir(), NewManager(nil)
		base := foxRecoveryFixture(t, root)
		for _, folder := range []string{"客户", "客户/订单"} {
			if err := user.Create(folder, nil); err != nil {
				t.Fatal(err)
			}
		}
		msg := appendFox(t, user, "客户/订单", foxOriginal(false))
		if wrongUID {
			msg = appendFox(t, user, "客户/订单", strings.Replace(foxOriginal(false), "shared@", "another@", 1))
		}
		setFoxLocation(t, base, msg, msg.UIDValidity)
		j := runAutomatic(t, sess, mgr, root)
		if wrongUID {
			if j.RecoveredCount != 0 || j.IncompleteCount != 1 {
				t.Fatal("错误的旧编号被用来跨目录认领邮件", j)
			}
			continue
		}
		if j.RecoveredCount != 1 || j.IncompleteCount != 0 {
			t.Fatal(j)
		}
		var count int
		err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN remote_mailboxes b ON b.id=m.remote_mailbox_id
 JOIN imap_folders f ON b.id=f.mailbox_id JOIN pst_messages p ON p.message_id=m.id
 WHERE m.remote_uid=? AND b.uid_validity=? AND b.remote_name='客户/订单' AND f.selectable AND f.present AND m.folder=b.local_folder AND p.folder_id=m.folder
 AND NOT EXISTS(SELECT 1 FROM pst_folders WHERE path='客户/订单')`, msg.UID, msg.UIDValidity).Scan(&count)
		if err != nil || count != 1 {
			t.Fatal("没有关联对应的子文件夹", count, err)
		}
		if j = runAutomatic(t, sess, mgr, root); j.RecoveredCount+j.UpdatedCount+j.ImportedCount != 0 {
			t.Fatal(j)
		}
		assertServerCount(t, user, "客户/订单", 1)
		assertServerCount(t, user, "INBOX", 0)
	}
}

func TestFoxmailRecoveryKeepsIncompleteSourceOnRetry(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	raw := foxOriginal(false)
	data, err := mailproto.ParseRawMessage([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "MailMasterData", "test@example.test_1")
	putClientFile(t, base, "parts/ignore", "none")
	meta := openCache(t, base, "mail.db", `CREATE TABLE MailMeta(LocalId INTEGER PRIMARY KEY,OrigDate,ReceivedDate,Subject,Froms,Sender,Tos,Ccs,MessageId,Mailbox,Unread,Starred,Deleted,HasAttachments);
 CREATE TABLE Mailbox(Id,DisplayName,Parent,Type);INSERT INTO Mailbox VALUES ('a','收件箱','',1);`)
	if _, err = meta.Exec(`INSERT INTO MailMeta VALUES(1,?,0,'主题','sender@example.test','','test@example.test','','shared@example.test','a',1,0,0,1)`, data.SentAt.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	openCache(t, base, "content.db", `CREATE TABLE MailContent(LocalId INTEGER PRIMARY KEY,MailId,ContentType,OrigBody,CompressType);
 INSERT INTO MailContent VALUES(1,1,0,'test正文',0);`)
	for i := range 2 {
		j := runAutomatic(t, sess, mgr, root)
		if j.IncompleteCount != 1 || j.RecoveredCount != 0 || j.ImportedCount != 2-2*i {
			t.Fatal(j)
		}
		for _, row := range j.Sources {
			if (row.Incomplete == 1) != (row.Client == "NetEase MailMaster") {
				t.Fatal("附件的来源变动", row)
			}
		}
	}
	appendFox(t, user, "INBOX", raw)
	j := runAutomatic(t, sess, mgr, root)
	if j.RecoveredCount != 1 || j.IncompleteCount != 0 || j.UpdatedCount != 1 || j.ImportedCount != 0 {
		t.Fatal(j)
	}
}
