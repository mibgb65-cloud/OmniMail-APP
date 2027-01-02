package mailimport

import (
	"strings"
	"testing"

	"omnimail/internal/mailimport/clients"
	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

func TestFoxmailRecoveryRejectsMismatchedOriginal(t *testing.T) {
	for _, tc := range []struct {
		name, old, new string
		image          bool
	}{
		{"正文多一位", "test正文", "test正文1", false},
		{"主题", "Subject: 主题", "Subject: 其他", false},
		{"发件人", "From: sender@", "From: another@", false},
		{"时间", "01:00:00", "01:00:01", false},
		{"空附件", "PDF data", "", false},
		{"用图片替代文件", "application/pdf", "image/png", false},
		{"无正文且收件人不同", "To: test@", "To: different@", true},
		{"图片引用断开", "cid:pic", "cid:other", true},
		{"内嵌图片编号不一致", "pic", "img", true},
		{"重复邮件编号头", "MIME-Version:", "Message-ID: <missing@example.test>\r\nMIME-Version:", true},
		{"重复发件人头", "MIME-Version:", "From: sender@example.test\r\nMIME-Version:", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sess, user := imapImportSession(t)
			root := t.TempDir()
			foxRecoveryFixture(t, root)
			good := foxOriginal(tc.image)
			raw := strings.ReplaceAll(good, tc.old, tc.new)
			if raw == good {
				t.Fatal("用例未修改原件")
			}
			appendFox(t, user, "INBOX", raw)
			job := runAutomatic(t, sess, NewManager(nil), root)
			if job.RecoveredCount != 0 || job.IncompleteCount != 1 || job.MissingBodyCount != 1 || job.TextOnlyCount != 1 || job.ImportedCount != 2 {
				t.Fatal(job)
			}
			var n int
			if err := sess.DB.QueryRow(`SELECT count(*) FROM messages WHERE remote_uid<>0 OR body_text LIKE '%test正文1%' OR has_attachments=1`).Scan(&n); err != nil || n != 0 {
				t.Fatal("误替换或关联", n, err)
			}
		})
	}
}

func TestFoxmailRecoveryDuplicateAndChangedMailbox(t *testing.T) {
	sess, user := imapImportSession(t)
	root := t.TempDir()
	foxRecoveryFixture(t, root)
	for range 2 {
		appendFox(t, user, "INBOX", foxOriginal(true))
	}
	p := appendFox(t, user, "INBOX", foxOriginal(false))
	if _, err := sess.DB.Exec(`INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,last_uid,updated_at) VALUES('a:INBOX','a','INBOX','inbox',?,43,1)`, p.UIDValidity+1); err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(nil)
	job := runAutomatic(t, sess, mgr, root)
	if job.RecoveredCount != 0 || job.IncompleteCount != 1 || job.MissingBodyCount != 1 {
		t.Fatal(job)
	}
	var n int
	if err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id CROSS JOIN remote_mailboxes b WHERE m.remote_uid=0 AND p.incomplete AND p.text_only AND b.uid_validity=? AND b.last_uid=43`, p.UIDValidity+1).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := sess.DB.Exec("UPDATE remote_mailboxes SET uid_validity=?", p.UIDValidity); err != nil {
		t.Fatal(err)
	}
	if job = runAutomatic(t, sess, mgr, root); job.RecoveredCount != 1 || job.UpdatedCount != 1 || job.IncompleteCount != 0 || job.MissingBodyCount != 1 {
		t.Fatal(job)
	}
	assertServerCount(t, user, "INBOX", 3)
}

func TestFoxmailRecoveryRequiresSameAccount(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	appendFox(t, user, "INBOX", foxOriginal(true))
	if _, err := sess.DB.Exec("UPDATE accounts SET email='other@example.test'"); err != nil {
		t.Fatal(err)
	}
	for _, archive := range []bool{true, false} {
		p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
		if err != nil || len(p.Sources) != 1 {
			t.Fatal(err)
		}
		s := p.Sources[0]
		dest := "a"
		if archive {
			dest = s.ArchiveID
		}
		_, err = mgr.StartClients(sess, ClientRequest{PreviewID: p.ID, Selections: []ClientSelection{{SourceID: s.ID, AccountID: dest, Automatic: archive}}})
		if err != nil {
			t.Fatal(err)
		}
		j := waitForClientJob(t, mgr)
		if j.RecoveredCount != 0 || j.MissingBodyCount != 1 || j.Sources[0].AccountID != dest {
			t.Fatal(j)
		}
	}
}

func TestFoxmailRecoveryAfterRegularSync(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	if j := runAutomatic(t, sess, mgr, root); j.IncompleteCount != 1 || j.MissingBodyCount != 1 {
		t.Fatal(j)
	}
	for i := range 2 {
		raw := foxOriginal(i == 1)
		data := appendFox(t, user, "INBOX", raw)
		if i == 0 {
			if _, err := sess.DB.Exec(`INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,updated_at) VALUES('a:INBOX','a','INBOX','inbox',?,1)`, data.UIDValidity); err != nil {
				t.Fatal(err)
			}
		}
		p, err := mailproto.ParseRawMessage([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		_, created, err := syncer.IngestMessage(sess.DB, sess.Blobs, nil, syncer.IngestInput{AccountID: "a", AccountEmail: "test@example.test", RemoteMailboxID: "a:INBOX", Folder: "inbox", RemoteUID: uint32(data.UID), RawBytes: []byte(raw), Parsed: p})
		if err != nil || created != (i == 1) {
			t.Fatal("收信归属错误", err, created)
		}
	}
	j := runAutomatic(t, sess, mgr, root)
	if j.IncompleteCount+j.MissingBodyCount+j.RecoveredCount+j.ImportedCount+j.UpdatedCount != 0 || j.SkippedDuplicate != 4 {
		t.Fatal(j)
	}
}
