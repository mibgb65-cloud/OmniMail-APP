package mailimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFoxmailRecoveryRestoresSiblingFolderOnFirstPass(t *testing.T) {
	for _, phase := range []string{"首次导入", "复导", "已移动"} {
		t.Run(phase, func(t *testing.T) {
			sess, user := imapImportSession(t)
			root, mgr := t.TempDir(), NewManager(nil)
			foxWithBox(t, root, "test")
			base := filepath.Join(root, "Foxmail 7.2", "Storage", "test@example.test")
			if err := os.Remove(filepath.Join(base, "Mime", "34.eml")); err != nil {
				t.Fatal(err)
			}
			foxMIMEIndex(t, base, map[uint32]string{
				32: "Content-Type: application/pdf\r\nContent-Disposition: attachment; filename=test.pdf",
				33: "Content-Type: image/png\r\nContent-ID: <pic>", 34: "Content-Type: text/html",
			})
			const folder = "客户/订单"
			if err := user.Create(folder, nil); err != nil {
				t.Fatal(err)
			}
			first := appendFox(t, user, folder, foxOriginal(false))
			appendFox(t, user, folder, foxOriginal(true))
			markup := strings.ReplaceAll(foxOriginal(false), "shared@", "other@")
			markup = strings.Replace(markup, "主题", "标题", 1)
			markup = strings.Replace(markup, "test正文", "<strong>副本</strong>", 1)
			markup = strings.Split(markup, "--part\r\nContent-Type: application")[0] + "--part--\r\n"
			appendFox(t, user, folder, markup)
			setFoxLocation(t, base, first, first.UIDValidity)
			var ids, uids [][]uint32
			for i := uint32(32); i <= 35; i++ {
				ids = append(ids, []uint32{i, 20})
				uids = append(uids, []uint32{i, i - 31})
			}
			for _, path := range []string{"Boxes/mId_bId.map", "sync/1/mid_bid.map"} {
				putClientFile(t, base, path, kvFile(1, ids...))
			}
			putClientFile(t, base, "sync/1/imapuid.map", kvFile(1, uids...))
			added, updated, custom := 4, 0, 4
			if phase != "首次导入" {
				if _, err := sess.DB.Exec("UPDATE accounts SET status='error'"); err != nil {
					t.Fatal(err)
				}
				if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 3 || j.RecoveredCount != 0 || j.IncompleteCount != 1 || j.MissingBodyCount != 1 {
					t.Fatal(j)
				}
				if _, err := sess.DB.Exec("UPDATE accounts SET status='connected'"); err != nil {
					t.Fatal(err)
				}
				added, updated = 1, 3
				if phase == "已移动" {
					if _, err := sess.DB.Exec("UPDATE messages SET folder='archive' WHERE rfc_message_id='deleted@example.test'"); err != nil {
						t.Fatal(err)
					}
					updated, custom = 2, 3
				}
			}
			j := runAutomatic(t, sess, mgr, root)
			if j.ImportedCount != added || j.UpdatedCount != updated || j.RecoveredCount != 3 || j.IncompleteCount+j.MissingBodyCount != 0 || j.SkippedDuplicate+added+updated != 4 {
				t.Fatal(j)
			}
			var count, bound, rich int
			err := sess.DB.QueryRow(`SELECT count(*),sum(m.remote_uid>0),sum(m.body_html_sanitized LIKE '%<strong>副本</strong>%')
 FROM messages m JOIN pst_messages p ON p.message_id=m.id JOIN remote_mailboxes b ON b.local_folder=m.folder
 WHERE m.account_id='a' AND p.folder_id=m.folder AND b.remote_name=?`, folder).Scan(&count, &bound, &rich)
			if err != nil || count != custom || bound != 3 || rich != 1 {
				t.Fatal("同一轮未能恢复文件夹和排版", err, count, bound, rich)
			}
			if j = runAutomatic(t, sess, mgr, root); j.ImportedCount+j.UpdatedCount+j.RecoveredCount != 0 || j.SkippedDuplicate != 4 {
				t.Fatal("重复导入再次移动了邮件", j)
			}
		})
	}
}

func TestFoxmailRecoveryAttachmentWithoutText(t *testing.T) {
	sess, user := imapImportSession(t)
	root := t.TempDir()
	base := foxFixture(t, root, "test")
	foxMIMEIndex(t, base, map[uint32]string{33: "Content-Disposition: inline; filename=test.pdf\r\nContent-Type: application/pdf"})
	raw := strings.NewReplacer("shared@", "missing@", "主题", "图片", "test正文", "", "Content-Disposition: attachment", "Content-Disposition: inline").Replace(foxOriginal(false))
	appendFox(t, user, "INBOX", raw)
	j := runAutomatic(t, sess, NewManager(nil), root)
	if j.MissingBodyCount != 0 || j.RecoveredCount != 1 || j.ImportedCount != 3 {
		t.Fatal(j)
	}
	var n int
	err := sess.DB.QueryRow(`SELECT count(*) FROM attachments a JOIN messages m ON a.message_id=m.id WHERE m.rfc_message_id='missing@example.test' AND a.status='ready' AND a.mime_type='application/pdf' AND m.has_attachments`).Scan(&n)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestFoxmailRecoveryAnotherLocation(t *testing.T) {
	for _, duplicate := range []string{"原位置已失效", "不同版本的草稿"} {
		t.Run(duplicate, func(t *testing.T) {
			sess, user := imapImportSession(t)
			root, mgr := t.TempDir(), NewManager(nil)
			base := foxRecoveryFixture(t, root)
			if err := user.Create("客户", nil); err != nil {
				t.Fatal(err)
			}
			original := appendFox(t, user, "客户", foxOriginal(true))
			setFoxLocation(t, base, original, original.UIDValidity)
			for _, path := range []string{"Boxes/mId_bId.map", "sync/1/mid_bid.map"} {
				putClientFile(t, base, path, kvFile(1, []uint32{32, 20}, []uint32{33, 20}))
			}
			putClientFile(t, base, "sync/1/imapuid.map", kvFile(1, []uint32{32, 8}, []uint32{33, uint32(original.UID)}))
			putClientFile(t, base, "Indexes/msgid/id_msgid.map", kvFile(1, []uint32{32, 2}, []uint32{33, 2}, []uint32{34, 3}))
			foxTexts(t, base, "msgBody/bodytxt_txt", true, map[uint32]string{32: "", 33: "", 34: "副本"})
			foxTexts(t, base, "subject/subject_txt", true, map[uint32]string{32: "图片", 33: "图片", 34: "标题"})
			const picture = "Content-Type: image/png\r\nContent-ID: <pic>"
			foxMIMEIndex(t, base, map[uint32]string{32: picture, 33: picture})
			want := 1
			if duplicate == "不同版本的草稿" {
				putClientFile(t, base, "Indexes/senddate.ind", kvFile(2, []uint32{32, 739000, 3600000}, []uint32{33, 739000, 3601000}, []uint32{34, 739000, 3600000}))
				want = 0
			}
			j := runAutomatic(t, sess, mgr, root)
			if j.RecoveredCount != want || j.MissingBodyCount != 1-want || j.ImportedCount != 1+want || j.SkippedDuplicate != 2 {
				t.Fatal("多份副本恢复错误", j)
			}
			j = runAutomatic(t, sess, mgr, root)
			if j.RecoveredCount+j.ImportedCount+j.UpdatedCount != 0 || j.MissingBodyCount != 1-want {
				t.Fatal("副本重复入库", j)
			}
		})
	}
}
