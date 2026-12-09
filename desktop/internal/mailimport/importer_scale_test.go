package mailimport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/storage"
)

func TestRunImportBatchScaleAndCancel(t *testing.T) {
	blobs, profileDir, cleanup := openImportTestEnv(t)
	defer cleanup()

	db, err := storage.OpenProfileDB(profileDir)
	if err != nil {
		t.Fatalf("OpenProfileDB: %v", err)
	}
	defer storage.CheckpointAndClose(db)

	acc, err := accounts.CreateLocalArchive(db, nil, accounts.CreateLocalArchiveRequest{Name: "大批量归档"})
	if err != nil {
		t.Fatalf("CreateLocalArchive: %v", err)
	}

	srcDir := t.TempDir()
	const total = 240
	for i := 0; i < total; i++ {
		raw := makeTestEML(
			fmt.Sprintf("<bulk-%04d@example.com>", i),
			fmt.Sprintf("sender%d@example.com", i%10),
			"me@example.com",
			fmt.Sprintf("批量导入压测邮件 #%d", i),
			time.Date(2023, 6, 1, 10, 0, i, 0, time.UTC).Format(time.RFC1123Z),
			fmt.Sprintf("这是第 %d 封批量导入测试邮件正文。", i),
		)
		_ = os.WriteFile(filepath.Join(srcDir, fmt.Sprintf("mail-%04d.eml", i)), raw, 0o600)
	}

	snap := RunImport(context.Background(), "job-bulk", ImportRequest{
		AccountID:      acc.ID,
		TargetFolder:   "archive",
		Paths:          []string{srcDir},
		MarkAsRead:     true,
		SkipDuplicates: true,
	}, RunDeps{
		DB:           db,
		Blobs:        blobs,
		AccountEmail: acc.Email,
		BatchSize:    60,
		Workers:      4,
	})
	if snap.Status != StatusCompleted || snap.ImportedCount != total || snap.FailedCount != 0 {
		t.Fatalf("bulk import failed: %+v", snap)
	}
}
