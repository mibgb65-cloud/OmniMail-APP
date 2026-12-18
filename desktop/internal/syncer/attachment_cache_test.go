package syncer

import (
	"bytes"
	"omnimail/internal/storage"
	"os"
	"strings"
	"testing"
)

func TestClearArchiveCacheAndReopenAttachment(t *testing.T) {
	db := unreadFixture(t, 1)
	blobs := storage.NewBlobStore(t.TempDir())
	raw := []byte("From: a@example.test\r\nTo: b@example.test\r\nSubject: History\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=b\r\n\r\n--b\r\nContent-Type: text/plain\r\n\r\nBody\r\n--b\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=hello.bin\r\n\r\nhello\r\n--b--\r\n")
	rawSHA, err := blobs.PutRawEML(raw)
	if err != nil {
		t.Fatal(err)
	}
	mustHistoryExec(t, db, `UPDATE messages SET remote_uid=0,remote_mailbox_id='',raw_blob_sha256=? WHERE id='1'`, rawSHA)
	store := func(id, body string, inline bool) string {
		sha, size, path, err := blobs.PutAttachment(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		mustHistoryExec(t, db, `INSERT INTO attachments(id,message_id,filename,size_bytes,status,is_inline,blob_sha256,local_path) VALUES(?,'1','hello.bin',?,'ready',?,?,?)`, id, size, inline, sha, path)
		return sha
	}
	sha := store("a", "hello", false)
	store("dup", "hello", false)
	store("pic", "photo", true)
	store("shared", "photo", false)
	draft := store("used", "logo", false)
	mustHistoryExec(t, db, `INSERT INTO draft_inline_images(id,draft_id,content_id,blob_sha256,created_at) VALUES('di','d','cid',?,1)`, draft)
	if n, err := blobs.EnforceAttachmentLimit(db, 0); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if n, err := blobs.ClearAllAttachmentCache(db); err != nil || n != 5 {
		t.Fatal(n, err)
	}
	checkCount(t, db, `SELECT count(*) FROM attachments WHERE status='ready'`, 3)
	if got, err := blobs.GetRawEML(rawSHA); err != nil || !bytes.Equal(raw, got) {
		t.Fatal("原件丢失", err)
	}
	if _, err = DownloadAttachment(t.Context(), db, nil, blobs, nil, nil, "a", 0); err != nil {
		t.Fatal(err)
	}
	for hash, want := range map[string]string{sha: "hello", draft: "logo"} {
		path, err := blobs.AttachmentPath(hash)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil || string(b) != want {
			t.Fatal("附件内容不一致", err)
		}
	}
	mustHistoryExec(t, db, `UPDATE messages SET raw_blob_sha256='',remote_uid=1 WHERE id='1'`)
	mustHistoryExec(t, db, `UPDATE attachments SET remote_blob_id='other-protocol' WHERE id='a'`)
	if n, err := blobs.ClearAllAttachmentCache(db); err != nil || n != 0 {
		t.Fatal("无恢复来源的文件被清理", n, err)
	}
}

func TestAttachmentCacheProtectsFilesSharedWithDraft(t *testing.T) {
	db := unreadFixture(t, 1)
	blobs := storage.NewBlobStore(t.TempDir())
	raw, err := blobs.PutRawEML([]byte("Subject: Archive\r\n\r\nBody"))
	if err != nil {
		t.Fatal(err)
	}
	sha, size, path, err := blobs.PutAttachment(strings.NewReader("shared"))
	if err != nil {
		t.Fatal(err)
	}
	mustHistoryExec(t, db, `UPDATE messages SET raw_blob_sha256=? WHERE id='1'`, raw)
	mustHistoryExec(t, db, `INSERT INTO attachments(id,message_id,filename,size_bytes,status,blob_sha256,local_path)
		VALUES('shared','1','hello.bin',?,'ready',?,?)`, size, sha, path)
	mustHistoryExec(t, db, `INSERT INTO drafts(id,account_id,attachments_json,updated_at)
		SELECT 'draft', account_id, json_array(json_object('filePath', ?)), 1 FROM messages WHERE id='1'`, path)
	if n, err := blobs.EnforceAttachmentLimit(db, 1); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if n, err := blobs.ClearAllAttachmentCache(db); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "shared" {
		t.Fatal("清理缓存后草稿附件应可用", err)
	}
	mustHistoryExec(t, db, `DELETE FROM drafts WHERE id='draft'`)
	if n, err := blobs.ClearAllAttachmentCache(db); err != nil || n != size {
		t.Fatal("删除草稿后应能清理原件可恢复的附件", n, err)
	}
}
