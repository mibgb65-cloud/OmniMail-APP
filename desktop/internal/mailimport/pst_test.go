package mailimport

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

func TestPSTScanAndUploadGuard(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.PsT")
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	_, summary, err := ScanPaths(t.Context(), []string{path, dir})
	if err != nil || summary.PSTCount != 1 || summary.TotalFiles != 1 || summary.MBOXCount != 0 {
		t.Fatal(err, summary)
	}
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, err := accounts.CreateLocalArchive(db, nil, accounts.CreateLocalArchiveRequest{Name: "Offline"})
	if err != nil {
		t.Fatal(err)
	}
	deps := RunDeps{DB: db, UploadPST: func(context.Context, string, string, func(syncer.PSTProgress)) error {
		t.Fatal("离线账户不能上传")
		return nil
	}}
	req := ImportRequest{AccountID: a.ID, Paths: []string{path}, UploadPST: true}
	if snap := RunImport(t.Context(), "one", req, deps); snap.Status != StatusFailed {
		t.Fatal(snap.Status)
	}
	req.UploadPST = false
	if snap := RunImport(t.Context(), "two", req, deps); snap.FailedCount != 1 || snap.ProcessedFiles != 1 || snap.ImportedCount != 0 {
		t.Fatal("损坏文件未记录失败")
	}
}

func TestPSTLocalThenRetry(t *testing.T) {
	samples := os.Getenv("OMNIMAIL_PST_SAMPLES")
	if samples == "" {
		t.Skip("未提供 go-pst 样例目录")
	}
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','Test','T','test@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1)`); err != nil {
		t.Fatal(err)
	}
	req := ImportRequest{AccountID: "a", Paths: []string{filepath.Join(samples, "support.pst")}, SkipDuplicates: true}
	deps := RunDeps{DB: db, Blobs: storage.NewBlobStore(dir), BatchSize: 3}
	s := RunImport(t.Context(), "local", req, deps)
	t.Logf("folders=%d saved=%d skipped=%d failures=%d", s.PSTFolders, s.ImportedCount, s.SkippedDuplicate, s.FailedCount)
	if s.Status != StatusCompleted || s.ImportedCount+s.SkippedDuplicate != 17 || s.FailedCount != 0 || s.PSTFolders != 5 {
		t.Fatal(s.ErrorMessage)
	}
	folders, err := mailfolders.List(db)
	if err != nil || len(folders) != 0 {
		t.Fatal("系统目录重复显示", err, len(folders))
	}
	var sent, drafts int
	if err := db.QueryRow(`SELECT SUM(folder='sent'),SUM(folder='drafts') FROM messages`).Scan(&sent, &drafts); err != nil || sent != 11 || drafts != 6 {
		t.Fatal("未归入系统文件夹", sent, drafts, err)
	}
	req.UploadPST = true
	called := false
	deps.UploadPST = func(ctx context.Context, account, job string, report func(syncer.PSTProgress)) error {
		called = true
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pst_messages p JOIN messages m ON p.message_id=m.id WHERE p.job_id=? AND m.folder=p.folder_id AND m.raw_blob_sha256<>''`, job).Scan(&n); err != nil || n != s.ImportedCount {
			t.Fatal("待补传邮件数错误", n, err)
		}
		return errors.New("模拟断线")
	}
	retry := RunImport(t.Context(), "retry", req, deps)
	if !called || retry.UploadFailed != 1 || retry.Status != StatusFailed || retry.ImportedCount != 0 || retry.SkippedDuplicate != 17 {
		t.Fatal("未能从本地补传", retry.Status, retry.ImportedCount, retry.SkippedDuplicate)
	}
}
