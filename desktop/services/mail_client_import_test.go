package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/profilemgr"
)

func TestClientMailImportService(t *testing.T) {
	contacts, sess := directoryFixture(t)
	svc := NewMailService(contacts.mgr, nil, nil)
	RegisterMailImportLifecycleHook(contacts.mgr, svc)
	ctx := t.Context()
	root := t.TempDir()
	if _, err := svc.DiscoverMailClients(ctx, root, ""); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("拒绝直接传入路径", err)
	}
	const raw = "From: s@example.test\r\nTo: r@example.test\r\nSubject: test\r\nMessage-ID: <same@example.test>\r\n\r\nbody\r\n"
	for _, name := range []string{"first", "business", "local"} {
		folder := filepath.Join(root, "Windows Live Mail", name+"@example.test", "Inbox")
		if err := os.MkdirAll(folder, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "one.eml"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// 从临时目录准备预览，后续通过真实服务入口复扫、执行、查询和切换工作空间。
	seed, err := svc.importer.DiscoverClients(ctx, sess, "", []clients.Root{{Path: root}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := svc.DiscoverMailClients(ctx, "auto", seed.ID)
	if err != nil || len(p.Sources) != 3 || p.ID == seed.ID {
		t.Fatal("复扫结果错误", err, p)
	}
	req := mailimport.ClientRequest{PreviewID: p.ID}
	for _, s := range p.Sources {
		id := strings.TrimSuffix(s.Email, "@example.test")
		if id == "local" {
			id = s.ArchiveID
		}
		req.Selections = append(req.Selections, mailimport.ClientSelection{SourceID: s.ID, AccountID: id})
	}
	job, err := svc.StartClientMailImport(req)
	if err != nil || job.ProfileID != sess.Meta.ID || job.TotalFiles != 3 || job.UploadRequested {
		t.Fatal("启动状态错误", err, job)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		state, err := svc.GetMailImportState()
		if err != nil || state.JobID != job.JobID || state.ProfileID != job.ProfileID {
			t.Fatal(err, state)
		}
		if state.FinishedAtMs != 0 {
			if state.Status != mailimport.StatusCompleted || state.ImportedCount != 3 || len(state.Sources) != 3 {
				t.Fatal("后台导入失败", state)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("后台导入超时", state)
		}
		time.Sleep(10 * time.Millisecond)
	}
	var count int
	if err = sess.DB.QueryRow("SELECT COUNT(DISTINCT account_id) FROM messages WHERE remote_uid=0").Scan(&count); err != nil || count != 3 {
		t.Fatal("不同账户的同一邮件应分别保存", count, err)
	}
	before, err := svc.DiscoverMailClients(ctx, "auto", p.ID)
	if err != nil {
		t.Fatal(err)
	}
	req.PreviewID = before.ID
	other, err := contacts.mgr.CreateProfile(profilemgr.CreateProfileRequest{Name: "切换导入空间"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = contacts.mgr.SwitchProfile(other.ID, ""); err != nil {
		t.Fatal(err)
	}
	if state, err := svc.GetMailImportState(); err != nil || state.Status != mailimport.StatusIdle || len(state.Sources) != 0 {
		t.Fatal("旧导入状态残留", err, state)
	}
	if _, err = svc.DiscoverMailClients(ctx, "auto", before.ID); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("跨空间重扫", err)
	}
	if _, err = svc.StartClientMailImport(req); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("跨空间导入", err)
	}
}
