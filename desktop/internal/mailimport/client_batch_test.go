package mailimport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

func clientSession(t *testing.T) (*profilemgr.Session, []string) {
	t.Helper()
	blobs, dir, _ := openImportTestEnv(t)
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.CheckpointAndClose(db) })
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	sess := &profilemgr.Session{Ctx: ctx, Cancel: cancel, DB: db, Blobs: blobs, ProfileDir: dir}
	var ids []string
	for _, name := range []string{"one", "two"} {
		account, err := accounts.CreateLocalArchive(db, nil, accounts.CreateLocalArchiveRequest{Name: name, Email: name + "@example.test"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, account.ID)
	}
	return sess, ids
}

func putClientFile(t *testing.T, root, name, content string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitForClientJob(t *testing.T, m *Manager) JobSnapshot {
	t.Helper()
	m.mu.Lock()
	done := m.done
	m.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("导入未结束")
		}
	}
	return m.State()
}

func TestClientBatchIsolationAndRetry(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	mgr.OnSessionOpened(sess)
	raw := string(makeTestEML("<same@example.test>", "from@example.test", "to@example.test", "demo", "", "body"))
	root := t.TempDir()
	putClientFile(t, root, "Foxmail/Storage/one@example.test/Inbox/message.eml", raw)
	putClientFile(t, root, "Thunderbird/test/ImapMail/one@example.test/Inbox", "From - Sun Dec 27 10:10:00 2026\r\n"+raw)
	putClientFile(t, root, "Mail/V10/two@example.test/Inbox.mbox/Messages/1.emlx", fmt.Sprintf("%d\n%s<plist>metadata</plist>", len(raw), raw))
	putClientFile(t, root, "Mail/V10/two@example.test/Inbox.mbox/Messages/2.emlx", "9999\nbad")
	putClientFile(t, root, "unselected/file.eml", raw)
	for iteration := range 2 {
		preview, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
		if err != nil || len(preview.Sources) != 4 {
			t.Fatalf("错误清单 %+v %v", preview, err)
		}
		req := ClientRequest{PreviewID: preview.ID}
		for _, source := range preview.Sources {
			account := map[string]string{"one@example.test": ids[0], "two@example.test": ids[1]}[source.Email]
			if account != "" {
				req.Selections = append(req.Selections, ClientSelection{SourceID: source.ID, AccountID: account})
			}
		}
		job, err := mgr.StartClients(sess, req)
		if err != nil || job.TotalFiles != 4 || len(job.Sources) != 3 {
			t.Fatalf("启动失败：%+v %v", job, err)
		}
		if _, err := mgr.StartClients(sess, req); err == nil {
			t.Fatal("重复提交成功")
		}
		result := waitForClientJob(t, mgr)
		if result.Status != StatusCompleted || result.ProcessedBytes != result.TotalBytes || result.FailedCount != 1 || result.ImportedCount != 2-iteration*2 || result.SkippedDuplicate != 1+iteration*2 || result.UploadRequested {
			t.Fatalf("错误进度 %+v", result)
		}
		for _, id := range ids {
			var count int
			if err := sess.DB.QueryRow("SELECT count(*) FROM messages WHERE account_id=? AND folder='inbox' AND remote_uid=0 AND body_text NOT LIKE '%metadata%'", id).Scan(&count); err != nil || count != 1 {
				t.Fatalf("跨账户判重或格式错误：%d %v", count, err)
			}
		}
	}
	mgr.OnSessionClosing(sess)
	if mgr.State().Status != StatusIdle {
		t.Fatal("切换空间未清除进度")
	}
}

func TestClientPreviewValidation(t *testing.T) {
	sess, ids := clientSession(t)
	m := NewManager(nil)
	m.OnSessionOpened(sess)
	root := t.TempDir()
	path := putClientFile(t, root, "first.eml", "old")
	other := putClientFile(t, root, "second.eml", "sample")
	p, err := m.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: path}})
	if err != nil {
		t.Fatal(err)
	}
	p2, err := m.DiscoverClients(t.Context(), sess, p.ID, []clients.Root{{Path: other}, {Path: path}})
	if err != nil || len(p2.Sources) != 2 {
		t.Fatalf("追加多个文件失败 %+v %v", p2, err)
	}
	first := ClientSelection{SourceID: p2.Sources[0].ID, AccountID: ids[0]}
	for _, bad := range []ClientRequest{
		{p.ID, []ClientSelection{first}}, {p2.ID, nil}, {p2.ID, []ClientSelection{first, first}},
		{p2.ID, []ClientSelection{first, {SourceID: p2.Sources[1].ID, AccountID: "missing"}}}, {p2.ID, []ClientSelection{{SourceID: path, AccountID: ids[0]}}},
	} {
		if _, err := m.StartClients(sess, bad); err == nil || m.State().Status != StatusIdle {
			t.Fatal("错误的来源映射被接受")
		}
	}
	putClientFile(t, root, "first.eml", "new text")
	if _, err := m.StartClients(sess, ClientRequest{p2.ID, []ClientSelection{first}}); err != nil {
		t.Fatal(err)
	}
	if job := waitForClientJob(t, m); job.Status != StatusFailed || job.FailedCount != 1 {
		t.Fatalf("来源已变化 %+v", job)
	}
}

func TestClientBatchCancel(t *testing.T) {
	sess, ids := clientSession(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var job JobSnapshot
	for _, id := range ids {
		job.Sources = append(job.Sources, SourceProgress{AccountID: id, Status: StatusIdle})
	}
	raw := makeTestEML("<cancel@example.test>", "from@example.test", "to@example.test", "demo", "", "body")
	path := putClientFile(t, t.TempDir(), "source.eml", string(raw))
	part := clientPart{files: []DiscoveredFile{{Path: path, Kind: SourceEML, SizeBytes: int64(len(raw))}}}
	var finals int
	result := runClients(ctx, job, []clientPart{part, part}, RunDeps{DB: sess.DB, Blobs: sess.Blobs,
		OnBatchImported: func(string, []string) { cancel() }, OnProgress: func(next JobSnapshot) {
			if next.FinishedAtMs != 0 {
				finals++
			}
		}})
	if result.Status != StatusCancelled || result.ImportedCount != 1 || result.Sources[1].Status != StatusIdle || finals != 1 {
		t.Fatalf("取消后继续执行 %+v", result)
	}
}

func TestEMLXLimitAndMarkup(t *testing.T) {
	for _, raw := range []string{"0\nx", "123\ntruncated", "-1\nabc", strings.Repeat("1", 5000)} {
		if _, _, err := readEMLX(strings.NewReader(raw), int64(len(raw))); err == nil {
			t.Fatal("无效长度被接受")
		}
	}
}
