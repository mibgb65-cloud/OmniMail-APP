package mailimport

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/syncer"
)

// Thunderbird 的状态头，以及 Outlook 和邮箱大师重建的 MIME 分隔符均与线上原件不同。
func TestImportExistingIMAPOriginal(t *testing.T) {
	for _, tc := range []struct {
		name, changed                   string
		upload, attachmentOnly, pending bool
	}{
		{"普通收信匹配已导入邮件", "", false, false, false},
		{"反向同步匹配已导入邮件", "", true, false, false},
		{"普通收信保留同编号的另一封邮件", "Local message", false, false, false},
		{"反向同步拒绝关联同编号的另一封邮件", "Local message", true, false, false},
		{"反向同步核对同名附件", "Local file", true, false, false},
		{"普通收信核对同名附件", "Local file", false, false, false},
		{"普通收信核对主题", "Test", false, false, false},
		{"反向同步核对主题", "Test", true, false, false},
		{"反向同步核对只有附件的邮件", "", true, true, false},
		{"普通收信核对只有附件的邮件", "", false, true, false},
		{"只有附件的邮件也要核对附件内容", "Local file", false, true, false},
		{"断线重试核对上传的原件", "", true, false, true},
		{"断线后收信核对上传的原件", "", false, false, true},
		{"断线重试遇到同编号的另一封邮件", "Local message", true, false, true},
		{"断线后收信遇到同编号的另一封邮件", "Local file", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sess, user := imapImportSession(t)
			mgr := NewManager(nil)
			root := t.TempDir()
			base := string(makeTestEML("<original@example.test>", "sender@example.test", "test@example.test", "Test subject", "Fri, 21 May 2021 12:00:00 +0800", "Local message"))
			base = strings.Replace(base, "Content-Type:", "Content-Type: multipart/mixed; boundary=part-one\r\n\r\n--part-one\r\nContent-Type:", 1)
			base += "--part-one\r\nContent-Disposition: attachment; filename=file.txt\r\nContent-Type: text/plain\r\n\r\nLocal file\r\n--part-one--\r\n"
			if tc.attachmentOnly {
				base = strings.Replace(base, "Local message", "", 1)
			}
			putClientFile(t, root, "test@example.test/Inbox/one.eml", base)
			local := runAutomatic(t, sess, mgr, root)
			if local.ImportedCount != 1 {
				t.Fatal(local)
			}
			remote := strings.ReplaceAll(base, "part-one", "part-two")
			remote = strings.Replace(remote, "Test subject", "Test   subject", 1)
			if tc.changed != "" {
				remote = strings.Replace(remote, tc.changed, "Other content", 1)
			}
			info, err := user.Append("INBOX", strings.NewReader(remote), &imap.AppendOptions{Time: time.Now()})
			if err != nil {
				t.Fatal(err)
			}
			if tc.pending {
				if _, err := sess.DB.Exec(`UPDATE pst_messages SET pending_box='a:INBOX'`); err != nil {
					t.Fatal(err)
				}
			}
			conflict := tc.changed != ""
			if tc.upload {
				plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", local.JobID, "")
				if err != nil {
					t.Fatal(err)
				}
				if _, err = mgr.StartSync(sess, nil, plan.ID, false); err != nil {
					t.Fatal(err)
				}
				result := waitForClientJob(t, mgr)
				if result.UploadedCount != 0 || (result.AlreadyRemote == 1) == conflict || (result.UploadFailed > 0) != conflict {
					t.Fatal("未能核实已存在的服务器邮件", result.AlreadyRemote, result.UploadFailed)
				}
			} else {
				_, err := sess.DB.Exec("INSERT INTO remote_mailboxes(id,account_id,local_folder,remote_name,uid_validity,updated_at) VALUES('a:INBOX','a','inbox','INBOX',?,1)", info.UIDValidity)
				if err != nil {
					t.Fatal(err)
				}
				_, created, err := syncer.IngestMessage(sess.DB, sess.Blobs, nil, syncer.IngestInput{AccountID: "a", RemoteMailboxID: "a:INBOX", Folder: "inbox", RemoteUID: uint32(info.UID), RawBytes: []byte(remote)})
				if err != nil || created != conflict {
					t.Fatal("收信重复入库或误合并", created, err)
				}
			}
			assertServerCount(t, user, "INBOX", 1)
			var uid uint32
			if err := sess.DB.QueryRow("SELECT remote_uid FROM messages m JOIN pst_messages p ON m.id=p.message_id WHERE account_id='a'").Scan(&uid); err != nil || (uid == uint32(info.UID)) == conflict {
				t.Fatal("错误的线上归属", uid, err)
			}
		})
	}
}
