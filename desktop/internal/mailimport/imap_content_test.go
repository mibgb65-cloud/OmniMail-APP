package mailimport

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/syncer"
)

func TestIMAPCompletesImportedTextCopy(t *testing.T) {
	for _, tc := range []struct {
		name             string
		upload, conflict bool
	}{
		{"后台收信补齐原件", false, false},
		{"反向同步找到原件", true, false},
		{"同编号的其他来信单独保留", false, true},
		{"反向同步不认领同编号的其他邮件", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sess, user := imapImportSession(t)
			db := sess.DB
			mgr := NewManager(nil)
			root := t.TempDir()
			plain := string(makeTestEML("<multiple@example.test>", "from@example.test", "test@example.test", "Test", "Fri, 21 May 2021 12:00:00 +0800", "Sample body"))
			putClientFile(t, root, "test@example.test/Inbox/copy.eml", plain)
			local := runAutomatic(t, sess, mgr, root)
			if local.ImportedCount != 1 {
				t.Fatal(local)
			}
			var id, thread string
			if err := db.QueryRow("SELECT id,thread_id FROM messages").Scan(&id, &thread); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`UPDATE pst_messages SET text_only=1,incomplete=1; UPDATE messages SET is_starred=1;
 INSERT INTO labels VALUES('label','Test','#aaa'); INSERT INTO message_labels SELECT id,'label' FROM messages`); err != nil {
				t.Fatal(err)
			}
			raw := strings.Replace(plain, "Content-Type:", "Content-Type: multipart/mixed; boundary=part\r\n\r\n--part\r\nContent-Type:", 1)
			raw += "--part\r\nContent-Type: text/plain\r\nContent-Disposition: attachment; filename=invoice.txt\r\n\r\nDocument\r\n--part--\r\n"
			if tc.conflict {
				raw = strings.Replace(raw, "Sample body", "Different message", 1)
			}
			data, err := user.Append("INBOX", strings.NewReader(raw), &imap.AppendOptions{Time: time.Now()})
			if err != nil {
				t.Fatal(err)
			}
			if tc.upload {
				plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", local.JobID, "")
				if err != nil || plan.TextOnly != 1 || plan.Incomplete != 1 {
					t.Fatal(plan, err)
				}
				if _, err := mgr.StartSync(sess, nil, plan.ID, false); err != nil {
					t.Fatal(err)
				}
				result := waitForClientJob(t, mgr)
				if result.UploadedCount != 0 || (result.AlreadyRemote == 1) == tc.conflict || (result.UploadFailed > 0) != tc.conflict {
					t.Fatal(result)
				}
			} else {
				if _, err = db.Exec(`INSERT INTO remote_mailboxes(id,account_id,local_folder,remote_name,uid_validity,updated_at)
 VALUES('a:INBOX','a','inbox','INBOX',?,1)`, data.UIDValidity); err != nil {
					t.Fatal(err)
				}
				in := syncer.IngestInput{AccountID: "a", AccountEmail: "test@example.test", RemoteMailboxID: "a:INBOX", Folder: "inbox", RemoteUID: uint32(data.UID), RawBytes: []byte(raw)}
				got, created, err := syncer.IngestMessage(db, sess.Blobs, nil, in)
				if err != nil || created != tc.conflict || (got == id) == tc.conflict {
					t.Fatal("来信与导入邮件的归属错误", created, err)
				}
			}
			assertServerCount(t, user, "INBOX", 1)
			var sha string
			var uid, partial, count int
			err = db.QueryRow(`SELECT m.raw_blob_sha256,m.remote_uid,p.text_only+p.incomplete,(SELECT count(*) FROM messages)
 FROM messages m JOIN pst_messages p ON m.id=p.message_id JOIN message_labels l ON l.message_id=m.id
 WHERE m.id=? AND m.thread_id=? AND m.is_starred=1 AND l.label_id='label' AND p.job_id=?`, id, thread, local.JobID).Scan(&sha, &uid, &partial, &count)
			if err != nil {
				t.Fatal(err)
			}
			stored, err := sess.Blobs.GetRawEML(sha)
			if err != nil {
				t.Fatal(err)
			}
			if tc.conflict {
				if string(stored) != plain || uid != 0 || partial != 2 {
					t.Fatal("不匹配的原件覆盖了本机邮件")
				}
				return
			}
			if string(stored) != raw || uid != int(data.UID) || partial != 0 || count != 1 {
				t.Fatal("未补齐导入邮件，或重复存储", uid, partial, count)
			}
			var n int
			err = db.QueryRow(`SELECT count(*) FROM attachments a JOIN messages_fts f ON a.message_id=f.message_id
 WHERE a.message_id=? AND a.filename='invoice.txt' AND a.status='ready' AND f.attachment_names='invoice.txt'`, id).Scan(&n)
			if err != nil || n != 1 {
				t.Fatal("附件或搜索索引不完整", n, err)
			}
			if pending, err := syncer.PendingImportAccounts(t.Context(), db, local.JobID); err != nil || len(pending) != 0 {
				t.Fatal(pending, err)
			}
		})
	}
}
