package mailimport

import (
	"strings"
	"testing"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

func TestReimportMovesLegacyArchiveAndPreservesEdits(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	for _, name := range []string{"Inbox", "已发送邮件", "客户/收件箱", "已删除邮件", "Junk", "个人/已发送", "草稿箱"} {
		id := map[string]string{"Inbox": "one", "已发送邮件": "two", "客户/收件箱": "three", "已删除邮件": "four", "Junk": "five", "个人/已发送": "six", "草稿箱": "seven"}[name]
		data := makeTestEML("<"+id+"@example.test>", "from@example.test", "one@example.test", id, "Fri, 21 May 2021 12:00:00 +0800", "Body")
		putClientFile(t, root, "one@example.test/"+name+"/1.eml", string(data))
	}
	req := ImportRequest{AccountID: ids[0], TargetFolder: "archive", Paths: []string{root}, SkipDuplicates: true}
	if job := RunImport(t.Context(), "old", req, RunDeps{DB: sess.DB, Blobs: sess.Blobs}); job.ImportedCount != 7 {
		t.Fatal(job)
	}
	if _, err := sess.DB.Exec(`DELETE FROM pst_messages; UPDATE messages SET folder='inbox' WHERE subject='four';
 UPDATE messages SET remote_uid=3,remote_mailbox_id='a:Archive' WHERE subject='five'`); err != nil {
		t.Fatal(err)
	}
	j := runAutomatic(t, sess, mgr, root)
	if j.UpdatedCount != 5 || j.ImportedCount != 0 || j.SkippedDuplicate != 2 {
		t.Fatal(j)
	}
	for subject, expected := range map[string]string{"one": "inbox", "two": "sent", "three": "客户/收件箱", "four": "inbox", "five": "archive", "six": "个人/已发送", "seven": "drafts"} {
		var got string
		if err := sess.DB.QueryRow(`SELECT coalesce(f.path,m.folder) FROM messages m LEFT JOIN pst_folders f ON f.id=m.folder WHERE m.subject=?`, subject).Scan(&got); err != nil || got != expected {
			t.Fatal(got, expected, err)
		}
	}
	if j = runAutomatic(t, sess, mgr, root); j.UpdatedCount != 0 || j.SkippedDuplicate != 7 || j.ImportedCount != 0 {
		t.Fatal(j)
	}
}

func TestLegacyArchiveRecoversMissingAttachments(t *testing.T) {
	for _, tc := range []struct {
		name, first, incoming string
		want                  int
	}{
		{"补充附件", "first", "first", 2},
		{"保留不一致的原件", "first", "different", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sess, _ := clientSession(t)
			mgr, root := NewManager(nil), t.TempDir()
			const path = "one@example.test/Sent/file.eml"
			store := func(parts ...string) {
				msg := string(makeTestEML("<mail@example.test>", "sender@example.test", "one@example.test", "Subject", "Fri, 21 May 2021 12:00:00 +0800", "Body"))
				msg = strings.Replace(msg, "Content-Type:", "Content-Type: multipart/mixed; boundary=part\r\n\r\n--part\r\nContent-Type:", 1)
				for _, part := range parts {
					msg += "--part\r\nContent-Type: text/plain\r\nContent-Disposition: attachment; filename=" + part + ".txt\r\n\r\n" + part + "\r\n"
				}
				putClientFile(t, root, path, msg+"--part--\r\n")
			}
			store(tc.first)
			if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 1 {
				t.Fatal(j)
			}
			if _, err := sess.DB.Exec(`DELETE FROM pst_messages;UPDATE messages SET folder='archive',is_starred=1`); err != nil {
				t.Fatal(err)
			}
			store(tc.incoming, "second")
			if j := runAutomatic(t, sess, mgr, root); j.UpdatedCount != 1 || j.ImportedCount != 0 {
				t.Fatal(j)
			}
			var count int
			err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN attachments a ON m.id=a.message_id
 WHERE folder='sent' AND is_starred=1 AND filename IN ('first.txt','second.txt') AND status='ready'`).Scan(&count)
			if err != nil || count != tc.want {
				t.Fatal(err, count, tc.want)
			}
			if j := runAutomatic(t, sess, mgr, root); j.UpdatedCount != 0 || j.SkippedDuplicate != 1 {
				t.Fatal(j)
			}
		})
	}
}

func TestReimportCompletesOnlyMatchingLocalCopy(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	source := "one@example.test/Inbox/1.eml"
	original := string(makeTestEML("<one@example.test>", "sender@example.test", "one@example.test", "Example", "Fri, 21 May 2021 12:00:00 +0800", "Old"))
	putClientFile(t, root, source, original)
	if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 1 {
		t.Fatal(j)
	}
	var id string
	if err := sess.DB.QueryRow(`SELECT id FROM messages`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.DB.Exec(`UPDATE pst_messages SET text_only=1;UPDATE messages SET is_starred=1`); err != nil {
		t.Fatal(err)
	}
	f, err := mailfolders.CreateLocal(sess.DB, ids[0], "", "自定义")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.MoveFolderLocalAndQueue(sess.DB, []string{id}, f.ID); err != nil {
		t.Fatal(err)
	}
	putClientFile(t, root, source, strings.Replace(original, "sender@", "other@", 1))
	if j := runAutomatic(t, sess, mgr, root); j.UpdatedCount != 0 {
		t.Fatal(j)
	}
	putClientFile(t, root, source, strings.Replace(original, "Old", "Complete", 1))
	if j := runAutomatic(t, sess, mgr, root); j.UpdatedCount != 1 || j.ImportedCount != 0 || j.SkippedDuplicate != 0 {
		t.Fatal(j)
	}
	var n int
	if err = sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id JOIN messages_fts s ON s.message_id=m.id
 WHERE m.id=? AND m.folder=? AND m.is_starred=1 AND m.body_text LIKE 'Complete%' AND s.body_text=m.body_text AND p.text_only=0`, id, f.ID).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if j := runAutomatic(t, sess, mgr, root); j.UpdatedCount != 0 || j.SkippedDuplicate != 1 {
		t.Fatal(j)
	}
}

func TestLegacyArchiveInvalidMessageID(t *testing.T) {
	sess, _ := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	raw := makeTestEML("<"+mailproto.ArchiveMessageID("double@odd@example.test")+">", "sender@example.test", "one@example.test", "Example", "Fri, 21 May 2021 12:00:00 +0800", "Body")
	putClientFile(t, root, "one@example.test/Sent/sample.eml", string(raw))
	if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 1 {
		t.Fatal(j)
	}
	if _, err := sess.DB.Exec(`DELETE FROM pst_messages;UPDATE messages SET folder='archive',rfc_message_id='',raw_headers='Message-ID: <double@odd@example.test>',raw_blob_sha256='previous'`); err != nil {
		t.Fatal(err)
	}
	if j := runAutomatic(t, sess, mgr, root); j.UpdatedCount != 1 || j.ImportedCount != 0 {
		t.Fatal(j)
	}
	if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 0 || j.SkippedDuplicate != 1 {
		t.Fatal(j)
	}
}

func TestReimportCompletesInboxAndRestoresSubfolder(t *testing.T) {
	sess, _ := clientSession(t)
	mgr := NewManager(nil)
	first, second := t.TempDir(), t.TempDir()
	raw := string(makeTestEML("<copy@example.test>", "from@example.test", "one@example.test", "Test subject", "Fri, 21 May 2021 12:00:00 +0800", "Text"))
	putClientFile(t, first, "one@example.test/Inbox/one.eml", raw)
	if job := runAutomatic(t, sess, mgr, first); job.ImportedCount != 1 {
		t.Fatal(job)
	}
	if _, err := sess.DB.Exec(`UPDATE pst_messages SET text_only=1;UPDATE messages SET is_starred=1`); err != nil {
		t.Fatal(err)
	}
	complete := strings.Replace(raw, "Text", "Text and more", 1)
	putClientFile(t, second, "one@example.test/客户/合同/one.eml", strings.Replace(complete, "Test subject", "Other subject", 1))
	if j := runAutomatic(t, sess, mgr, second); j.UpdatedCount != 0 || j.SkippedDuplicate != 1 {
		t.Fatal("同一编号但主题不同", j)
	}
	putClientFile(t, second, "one@example.test/客户/合同/one.eml", strings.Replace(complete, "Test subject", "Test   subject", 1))
	job := runAutomatic(t, sess, mgr, second)
	var n int
	err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id JOIN pst_folders f ON f.id=m.folder
 JOIN messages_fts s ON s.message_id=m.id AND s.subject=m.subject
 WHERE f.path='客户/合同' AND p.folder_id=m.folder AND p.job_id=? AND NOT p.text_only AND m.is_starred=1 AND m.body_text LIKE 'Text and more%'`, job.JobID).Scan(&n)
	if err != nil || n != 1 || job.UpdatedCount != 1 || job.ImportedCount != 0 {
		t.Fatal("补齐内容后没有恢复文件夹", n, err, job)
	}
}
