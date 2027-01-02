package mailimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/syncer"
)

func TestFoxmailRecoveryPartialLocalFile(t *testing.T) {
	for _, source := range []string{
		"正文索引未收录", "无正文索引", "POP 无正文索引", "邮件头", "缓存缺附件",
		"附件截断", "附件编码损坏", "附件内容为空", "空白正文", "损坏的记录",
	} {
		t.Run(source, func(t *testing.T) {
			sess, user := imapImportSession(t)
			root, mgr := t.TempDir(), NewManager(nil)
			base := foxRecoveryFixture(t, root)
			raw := foxOriginal(false)
			remote := appendFox(t, user, "INBOX", raw)
			if source != "POP 无正文索引" {
				setFoxLocation(t, base, remote, remote.UIDValidity)
			}
			const bodyTable = "Indexes/msgBody/bodytxt_txt"
			switch source {
			case "正文索引未收录":
				putClientFile(t, base, bodyTable+".map", kvFile(2, []uint32{33, 0, 0}))
			case "无正文索引", "POP 无正文索引":
				for _, ext := range []string{".map", ".rec0"} {
					if err := os.Remove(filepath.Join(base, bodyTable+ext)); err != nil {
						t.Fatal(err)
					}
				}
			case "邮件头":
				header, _, _ := strings.Cut(raw, "\r\n\r\n")
				putClientFile(t, base, "Mails/0/1/32", header+"\r\n\r\n")
			case "缓存缺附件":
				partial, _, _ := strings.Cut(raw, "--part\r\nContent-Type: application")
				putClientFile(t, base, "Mails/0/1/32", partial+"--part--\r\n")
			case "附件截断":
				putClientFile(t, base, "Mails/0/1/32", strings.TrimSuffix(raw, "data\r\n--part--\r\n"))
			case "附件编码损坏":
				bad := strings.Replace(raw, "\r\n\r\nPDF data", "\r\nContent-Transfer-Encoding: base64\r\n\r\nQUJD!!!=", 1)
				putClientFile(t, base, "Mails/0/1/32", bad)
			case "附件内容为空":
				putClientFile(t, base, "Mails/0/1/32", strings.Replace(raw, "PDF data", "", 1))
			case "空白正文":
				header, _, _ := strings.Cut(raw, "--part\r\n")
				putClientFile(t, base, "Mails/0/1/32", header+"--part\r\nContent-Type: text/html\r\n\r\n<p> </p>\r\n--part--\r\n")
			case "损坏的记录":
				putClientFile(t, base, bodyTable+".map", kvFile(2, []uint32{32, 0xffffffc0, 8}))
			}
			j := runAutomatic(t, sess, mgr, root)
			if source == "损坏的记录" {
				if j.RecoveredCount != 0 || j.UnavailableCount == 0 {
					t.Fatal("越界的记录被用来认领原件", j)
				}
				return
			}
			if j.RecoveredCount != 1 || j.IncompleteCount != 0 {
				t.Fatal(j)
			}
			var sha string
			err := sess.DB.QueryRow(`SELECT m.raw_blob_sha256 FROM messages m JOIN attachments a ON a.message_id=m.id
 WHERE m.rfc_message_id='shared@example.test' AND m.remote_uid=? AND a.status='ready'`, remote.UID).Scan(&sha)
			if err != nil {
				t.Fatal(err)
			}
			saved, err := sess.Blobs.GetRawEML(sha)
			if err != nil || string(saved) != raw {
				t.Fatal("邮件或附件缺失", err)
			}
			if j = runAutomatic(t, sess, mgr, root); j.ImportedCount+j.UpdatedCount+j.RecoveredCount != 0 {
				t.Fatal(j)
			}
		})
	}
}

func TestFoxmailRecoveryRejectsTruncatedRegularSync(t *testing.T) {
	sess, user := imapImportSession(t)
	root := t.TempDir()
	foxRecoveryFixture(t, root)
	if j := runAutomatic(t, sess, NewManager(nil), root); j.IncompleteCount != 1 {
		t.Fatal(j)
	}
	var before string
	if err := sess.DB.QueryRow("SELECT raw_blob_sha256 FROM messages WHERE rfc_message_id='shared@example.test'").Scan(&before); err != nil {
		t.Fatal(err)
	}
	raw := strings.TrimSuffix(foxOriginal(false), "--part--\r\n")
	msg := appendFox(t, user, "INBOX", raw)
	if _, err := sess.DB.Exec(`INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,updated_at) VALUES('a:INBOX','a','INBOX','inbox',?,1)`, msg.UIDValidity); err != nil {
		t.Fatal(err)
	}
	_, _, err := syncer.IngestMessage(sess.DB, sess.Blobs, nil, syncer.IngestInput{AccountID: "a", AccountEmail: "test@example.test", RemoteMailboxID: "a:INBOX", Folder: "inbox", RemoteUID: uint32(msg.UID), RawBytes: []byte(raw)})
	if err != nil {
		t.Fatal(err)
	}
	var n int
	err = sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id
 WHERE m.raw_blob_sha256=? AND p.incomplete AND m.remote_uid=0`, before).Scan(&n)
	if err != nil || n != 1 {
		t.Fatal("截断的附件覆盖了本机邮件", n, err)
	}
}

func TestFoxmailRecoveryPreservesCompleteLocalAttachment(t *testing.T) {
	for _, changed := range []bool{false, true} {
		sess, user := imapImportSession(t)
		root, mgr := t.TempDir(), NewManager(nil)
		base := foxRecoveryFixture(t, root)
		foxMIMEIndex(t, base, map[uint32]string{32: "Content-Type: application/pdf\r\nContent-Type: application/zip"})
		second := "--part\r\nContent-Type: application/zip\r\nContent-Disposition: attachment; filename=test.zip\r\n\r\nZIP data\r\n"
		raw := strings.Replace(foxOriginal(false), "--part--", second+"--part--", 1)
		putClientFile(t, base, "Mails/0/1/32", strings.TrimSuffix(raw, "data\r\n--part--\r\n"))
		if changed {
			raw = strings.Replace(raw, "PDF data", "changed", 1)
		}
		appendFox(t, user, "INBOX", raw)
		job := runAutomatic(t, sess, mgr, root)
		want := 2
		if changed {
			want = 1
		}
		if job.RecoveredCount != want-1 || job.IncompleteCount != 2-want {
			t.Fatal("未核对已保存附件", job)
		}
		var n int
		var file string
		err := sess.DB.QueryRow(`SELECT count(*), min(CASE WHEN a.mime_type='application/pdf' THEN a.local_path END)
 FROM attachments a JOIN messages m ON m.id=a.message_id WHERE m.rfc_message_id='shared@example.test' AND a.status='ready'`).Scan(&n, &file)
		if err != nil || n != want {
			t.Fatal(n, err)
		}
		data, err := os.ReadFile(file)
		if err != nil || string(data) != "PDF data" {
			t.Fatal("覆盖了已保存的附件", err)
		}
	}
}

func TestFoxmailRecoveryStorageRetry(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	appendFox(t, user, "INBOX", foxOriginal(false))
	appendFox(t, user, "INBOX", foxOriginal(true))
	if _, err := sess.DB.Exec(`CREATE TRIGGER fail_recovery BEFORE INSERT ON attachments BEGIN SELECT RAISE(ABORT, 'test'); END`); err != nil {
		t.Fatal(err)
	}
	job := runAutomatic(t, sess, mgr, root)
	if !job.Sources[0].RecoveryInterrupted || job.RecoveredCount != 0 || job.MissingBodyCount != 1 || job.IncompleteCount != 1 {
		t.Fatal("保存失败后统计错误", job)
	}
	var n int
	err := sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id
 WHERE m.rfc_message_id='shared@example.test' AND p.incomplete AND p.text_only AND m.remote_uid=0 AND NOT m.has_attachments`).Scan(&n)
	if err != nil || n != 1 {
		t.Fatal("本机副本未回滚", n, err)
	}
	if _, err := sess.DB.Exec("DROP TRIGGER fail_recovery"); err != nil {
		t.Fatal(err)
	}
	job = runAutomatic(t, sess, mgr, root)
	if job.Sources[0].RecoveryInterrupted || job.RecoveredCount != 2 || job.ImportedCount != 1 || job.UpdatedCount != 1 || job.MissingBodyCount+job.IncompleteCount != 0 {
		t.Fatal("保存失败后无法再次导入", job)
	}
}
