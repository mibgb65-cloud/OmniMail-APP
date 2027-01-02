package mailimport

import (
	"encoding/binary"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"omnimail/internal/mailfolders"
	"omnimail/internal/syncer"
)

func foxRecoveryFixture(t *testing.T, root string) string {
	t.Helper()
	base := foxFixture(t, root, "test")
	foxMIMEIndex(t, base, map[uint32]string{
		32: "Content-Type: application/pdf\r\nContent-Disposition: attachment; filename=test.pdf",
		33: "Content-Type: image/png\r\nContent-ID: <pic>",
	})
	return base
}

func foxMIMEIndex(t *testing.T, base string, headers map[uint32]string) {
	t.Helper()
	data := make([]byte, 128)
	copy(data, "RECF")
	var rows [][]uint32
	for id, header := range headers {
		block := make([]byte, 128)
		copy(block, []byte{0xf4, 0xea, 7, byte(len(header))})
		copy(block[12:], header)
		rows = append(rows, []uint32{id, uint32(len(data)), uint32(len(header))})
		data = append(data, block...)
	}
	putClientFile(t, base, "Mime/Decode.map", kvFile(2, rows...))
	putClientFile(t, base, "Mime/Decode.rec0", string(data))
}

func foxOriginal(image bool) string {
	day := time.Time{}.AddDate(0, 0, 739000-1)
	y, m, d := day.Date()
	date := time.Date(y, m, d, 1, 0, 0, 0, time.Local).Format(time.RFC1123Z)
	id, subject, body := "shared", "主题", "test正文"
	part := "Content-Type: application/pdf\r\nContent-Disposition: attachment; filename=test.pdf\r\n\r\nPDF data"
	if image {
		id, subject, body = "missing", "图片", `<img src="cid:pic">`
		part = "Content-Type: image/png\r\nContent-Disposition: inline; filename=test.png\r\nContent-ID: <pic>\r\n\r\nPicture"
	}
	raw := string(makeTestEML("<"+id+"@example.test>", "sender@example.test", "test@example.test", subject, date, body))
	raw = strings.Replace(raw, "Content-Type: text/plain", "Content-Type: multipart/mixed; boundary=part\r\n\r\n--part\r\nContent-Type: text/html", 1)
	return raw + "--part\r\n" + part + "\r\n--part--\r\n"
}

func appendFox(t *testing.T, user *imapmemserver.User, name, raw string) *imap.AppendData {
	t.Helper()
	data, err := user.Append(name, strings.NewReader(raw), &imap.AppendOptions{Time: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func setFoxLocation(t *testing.T, base string, data *imap.AppendData, valid uint32) {
	t.Helper()
	for _, path := range []string{"Boxes/mId_bId.map", "sync/1/mid_bid.map"} {
		putClientFile(t, base, path, kvFile(1, []uint32{32, 20}))
	}
	putClientFile(t, base, "sync/1/imapuid.map", kvFile(1, []uint32{32, uint32(data.UID)}))
	putClientFile(t, base, "sync/1/box_sync.map", kvFile(2, []uint32{20, 128, 106}))
	buf := make([]byte, 256)
	copy(buf, "RECF")
	copy(buf[128:], []byte{0xf4, 0xea, 7, 106})
	copy(buf[140+87:], "UIDValidity")
	binary.LittleEndian.PutUint32(buf[140+102:], valid)
	putClientFile(t, base, "sync/1/box_sync.rec0", string(buf))
}

func TestFoxmailDirectRecovery(t *testing.T) {
	for _, tc := range []string{"同目录编号", "目录版本变化", "原来使用POP", "旧编号已被复用"} {
		t.Run(tc, func(t *testing.T) {
			sess, user := imapImportSession(t)
			root, mgr := t.TempDir(), NewManager(nil)
			base := foxRecoveryFixture(t, root)
			first := appendFox(t, user, "INBOX", foxOriginal(false))
			second := appendFox(t, user, "INBOX", foxOriginal(true))
			switch tc {
			case "同目录编号":
				setFoxLocation(t, base, first, first.UIDValidity)
			case "目录版本变化":
				setFoxLocation(t, base, first, first.UIDValidity+1)
			case "旧编号已被复用":
				setFoxLocation(t, base, second, second.UIDValidity)
			}
			job := runAutomatic(t, sess, mgr, root)
			if job.ImportedCount != 3 || job.UpdatedCount != 0 || job.MissingBodyCount+job.IncompleteCount+job.TextOnlyCount != 0 || job.RecoveredCount != 2 || job.Sources[0].Recovered != 2 || job.SkippedDuplicate != 1 {
				t.Fatal("导入正文和附件", job)
			}
			for i, data := range []*imap.AppendData{first, second} {
				var sha, part, html string
				err := sess.DB.QueryRow(`SELECT m.raw_blob_sha256,a.local_path,m.body_html_sanitized FROM messages m JOIN attachments a ON a.message_id=m.id
 JOIN pst_messages p ON p.message_id=m.id JOIN messages_fts s ON s.message_id=m.id
 WHERE m.remote_mailbox_id='a:INBOX' AND m.remote_uid=? AND m.folder='inbox' AND NOT p.text_only AND NOT p.incomplete AND a.status='ready' AND a.is_inline=? AND s.body_text=m.body_text`, data.UID, i).Scan(&sha, &part, &html)
				if err != nil {
					t.Fatal(err)
				}
				got, err := sess.Blobs.GetRawEML(sha)
				if err != nil || string(got) != foxOriginal(i == 1) {
					t.Fatal("保存原件错误", i, err)
				}
				file, err := os.ReadFile(part)
				if err != nil || string(file) != []string{"PDF data", "Picture"}[i] || i == 1 && !strings.Contains(html, "omnimail-cid") {
					t.Fatal("附件或图片错误", i, err, html)
				}
			}
			status, err := user.Status("INBOX", &imap.StatusOptions{NumUnseen: true})
			if err != nil || status.NumUnseen == nil || *status.NumUnseen != 2 {
				t.Fatal("线上已读状态变动", err)
			}
			if job = runAutomatic(t, sess, mgr, root); job.RecoveredCount+job.ImportedCount+job.UpdatedCount+job.MissingBodyCount+job.IncompleteCount != 0 {
				t.Fatal("重复导入", job)
			}
			assertServerCount(t, user, "INBOX", 2)
			assertServerCount(t, user, "Sent", -1)
		})
	}
}

func TestFoxmailOfflineAndReimport(t *testing.T) {
	sess, user := imapImportSession(t)
	root, mgr := t.TempDir(), NewManager(nil)
	foxRecoveryFixture(t, root)
	if _, err := sess.DB.Exec("UPDATE accounts SET status='error'"); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		job := runAutomatic(t, sess, mgr, root)
		if job.ImportedCount != 2-2*i || job.RecoveredCount != 0 || job.IncompleteCount != 1 || job.MissingBodyCount != 1 {
			t.Fatal("离线结果", job)
		}
	}
	var id string
	if err := sess.DB.QueryRow("SELECT id FROM messages WHERE rfc_message_id='shared@example.test'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	f, err := mailfolders.CreateLocal(sess.DB, "a", "", "整理")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.MoveFolderLocalAndQueue(sess.DB, []string{id}, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = sess.DB.Exec(`UPDATE accounts SET status='connected';UPDATE messages SET is_starred=1;
 INSERT INTO labels VALUES('label','test','#abc');INSERT INTO message_labels SELECT id,'label' FROM messages`); err != nil {
		t.Fatal(err)
	}
	appendFox(t, user, "INBOX", foxOriginal(false))
	appendFox(t, user, "INBOX", foxOriginal(true))
	job := runAutomatic(t, sess, mgr, root)
	if job.ImportedCount != 1 || job.UpdatedCount != 1 || job.SkippedDuplicate != 2 || job.RecoveredCount != 2 || job.IncompleteCount+job.MissingBodyCount != 0 {
		t.Fatal("复导结果", job)
	}
	var count int
	err = sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN message_labels l ON m.id=l.message_id JOIN attachments a ON m.id=a.message_id
 WHERE m.id=? AND m.folder=? AND m.remote_uid=0 AND m.is_unread=1 AND m.is_starred=1 AND l.label_id='label' AND a.status='ready'`, id, f.ID).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal("复导覆盖了本机整理", count, err)
	}
}
