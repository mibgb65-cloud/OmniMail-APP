package mailimport

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mailimport/clients"
	"omnimail/internal/mailproto"
)

func TestApplePartialAndFlags(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "Mail", "V10", "one@example.test", "Inbox.mbox", "Data", "5")
	data := strings.Repeat("part-1", 6007)
	img := "binary\x00file\xfd\xff"
	body := strings.Join([]string{
		"From: sender@example.test", "To: one@example.test", "Subject: Apple", "Message-ID: <apple@example.test>",
		"MIME-Version: 1.0", "Content-Type: multipart/mixed; boundary=A", "",
		"--A", "Content-Type: multipart/related; boundary=B", "",
		"--B", "Content-Type: text/plain; charset=utf-8", "", "正文",
		"--B", "Content-Type: image/jpeg; name=photo.jpg", "Content-Disposition: attachment; filename=photo.jpg", "Content-Transfer-Encoding: base64", "X-Apple-Content-Length: 16", "", "", "--B--",
		"--A", "Content-Type: application/octet-stream; name=data.bin", "Content-Disposition: attachment; filename=data.bin", "X-Apple-Content-Length: 48504", "", "", "--A--", ""}, "\n")
	emlx := func(raw string, flag int) string {
		return fmt.Sprintf("%d\n%s<plist version='1.0'><dict><key>flags</key><integer>%d</integer></dict></plist>", len(raw), raw, flag)
	}
	putClientFile(t, base, "Messages/11.partial.emlx", emlx(body, 16))
	putClientFile(t, base, "Attachments/11/1.2/photo.jpg", img)
	path := putClientFile(t, base, "Attachments/11/2/data.bin", data)
	putClientFile(t, base, "Messages/12.emlx", emlx(string(makeTestEML("<read@example.test>", "one@example.test", "two@example.test", "read", "", "text")), 1))
	putClientFile(t, base, "Messages/13.emlx", emlx(body, 2))
	putClientFile(t, base, "Messages/14.partial.emlx", emlx(body, 0))
	putClientFile(t, base, "Attachments/14/1.2/photo.jpg", img)
	putClientFile(t, base, "Messages/15.partial.emlx", emlx(body, 0))
	sess, ids := clientSession(t)
	m := NewManager(nil)
	preview, err := m.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(preview.Sources) != 1 || len(preview.Notices) != 1 || preview.Sources[0].TotalFiles != 4 {
		t.Fatal(preview, err)
	}
	source := preview.Sources[0]
	original := m.preview.catalog.Files[source.ID][0]
	if _, err = m.StartClients(sess, ClientRequest{preview.ID, []ClientSelection{{SourceID: source.ID, AccountID: ids[0]}}}); err != nil {
		t.Fatal(err)
	}
	result := waitForClientJob(t, m)
	if result.ImportedCount != 2 || result.ExcludedCount != 1 || result.FailedCount != 1 || result.ProcessedBytes != result.TotalBytes {
		t.Fatal(result)
	}
	var sha string
	if err = sess.DB.QueryRow("SELECT raw_blob_sha256 FROM messages WHERE is_unread=1 AND is_starred=1 AND has_attachments=1").Scan(&sha); err != nil {
		t.Fatal(err)
	}
	raw, err := sess.Blobs.GetRawEML(sha)
	if err != nil || bytes.Contains(raw, []byte("X-Apple-Content-Length")) {
		t.Fatal("未替换外置附件", err)
	}
	msg, err := mailproto.ParseRawMessage(raw)
	if err != nil || !strings.Contains(msg.BodyText, "正文") || len(msg.Attachments) != 2 || string(msg.Attachments[0].Data) != img || string(msg.Attachments[1].Data) != data {
		t.Fatal("邮件还原失败", err)
	}
	if err = os.WriteFile(path, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = readSingleMessage(original); err == nil {
		t.Fatal("读取了扫描后已替换的附件")
	}
}

func TestAppleFlags(t *testing.T) {
	for _, n := range []int{0, 1, 2, 16, 17} {
		raw := fmt.Sprintf("<plist version='1.0'><dict><key>flags</key><integer>%d</integer></dict></plist>", n)
		f := appleFlags(strings.NewReader(raw))
		if !f.known || f.read != (n&1 != 0) || f.removed != (n&2 != 0) || f.starred != (n&16 != 0) {
			t.Fatal(n, f)
		}
	}
}
