package mailimport

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mailimport/clients"
)

func TestFoxmailImport(t *testing.T) {
	root := t.TempDir()
	marker := string(foxMarker)
	raw := string(makeTestEML("<one@example.test>", "from@example.test", "to@example.test", "demo", "", "body"))
	multi := "From: from@example.test\r\nMessage-ID: <two@example.test>\r\nContent-Type: multipart/mixed; boundary=ABC\r\n\r\n--ABC\r\nContent-Type: text/plain\r\n\r\ntext\r\n--ABC--\r\n"
	header := "ARCF\x01\x00\x00\x00" + strings.Repeat("a", (128<<10)-14)
	putClientFile(t, root, "one@example.test.fox", header+marker+multi+"i\x00n\x00d\x00e\x00x"+marker+"bad"+marker+raw)
	const size = 176
	index := make([]byte, 64+2*size)
	binary.LittleEndian.PutUint32(index[5:], 2)
	first := index[64:]
	first[0], first[4] = 1, 1
	second := index[64+size:]
	second[0] = 2
	binary.LittleEndian.PutUint32(second[5:], uint32(len(marker)+len(raw)))
	putClientFile(t, root, "Foxmail/Storage/two@example.test/Inbox.IND", string(index))
	putClientFile(t, root, "Foxmail/Storage/two@example.test/Inbox.BOX", marker+raw+marker+multi+marker+raw)
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) != 2 {
		t.Fatalf("%+v %v", p, err)
	}
	req := ClientRequest{PreviewID: p.ID}
	for _, src := range p.Sources {
		if src.Client != "Foxmail" {
			t.Fatal(src)
		}
		id := map[string]string{"one@example.test": ids[0], "two@example.test": ids[1]}[src.Email]
		req.Selections = append(req.Selections, ClientSelection{SourceID: src.ID, AccountID: id})
	}
	if _, err := mgr.StartClients(sess, req); err != nil {
		t.Fatal(err)
	}
	result := waitForClientJob(t, mgr)
	if result.ImportedCount != 3 || result.FailedCount != 1 || result.SkippedDuplicate != 0 || result.ProcessedFiles != 2 {
		t.Fatalf("%+v", result)
	}
	for i, id := range ids {
		var count int
		if err := sess.DB.QueryRow("SELECT count(*) FROM messages WHERE account_id=?", id).Scan(&count); err != nil || count != 2-i {
			t.Fatalf("%v %d", err, count)
		}
		var sha string
		if err := sess.DB.QueryRow("SELECT raw_blob_sha256 FROM messages WHERE account_id=? AND rfc_message_id='two@example.test'", id).Scan(&sha); err != nil {
			t.Fatal(err)
		}
		if data, err := sess.Blobs.GetRawEML(sha); err != nil || string(data) != multi {
			t.Fatal("MIME 内容包含额外索引或被截断")
		}
	}
}

func TestClientPSTSample(t *testing.T) {
	samples := os.Getenv("OMNIMAIL_PST_SAMPLES")
	if samples == "" {
		t.Skip("未提供 PST 样本目录")
	}
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	path := filepath.Join(samples, "support.pst")
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: path}})
	if err != nil || len(p.Sources) != 1 || p.Sources[0].Client != "Outlook" {
		t.Fatal(err, p)
	}
	if _, err := mgr.StartClients(sess, ClientRequest{p.ID, []ClientSelection{{SourceID: p.Sources[0].ID, AccountID: ids[0]}}}); err != nil {
		t.Fatal(err)
	}
	job := waitForClientJob(t, mgr)
	if job.Status != StatusCompleted || job.UploadRequested || job.FailedCount != 0 || job.ImportedCount+job.SkippedDuplicate != 17 || job.PSTFolders != 5 {
		t.Fatalf("%+v", job)
	}
}
