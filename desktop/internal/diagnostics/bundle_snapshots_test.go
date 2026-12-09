package diagnostics

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

func TestExportDiagnosticBundleIncludesWorkerSnapshotsAndRedactedSyncLog(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("diag-snap", dir)
	if err != nil {
		t.Fatal(err)
	}
	sess := &profilemgr.Session{
		ProfileDir: dir,
		DB:         db,
		Vault:      vault,
		Blobs:      storage.NewBlobStore(dir),
	}

	logDir := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		t.Fatal(err)
	}
	rawRolling := "2026-12-01T10:00:00Z [IMAP/auth] Authorization: Bearer ya29.SECRET_ROLLING_TOKEN\n"
	if err := os.WriteFile(filepath.Join(logDir, "sync.log"), []byte(rawRolling), 0o600); err != nil {
		t.Fatal(err)
	}

	snapshots := []syncer.WorkerSnapshot{{
		AccountID:      "acc-qq",
		Running:        true,
		TriggerSource:  "manual",
		Stage:          "正在拉取收件箱邮件（2/8）",
		CurrentMailbox: "INBOX",
		Route:          "直连",
		StartedAtMs:    1700000000000,
		ElapsedMs:      19500,
	}}

	zipPath, err := ExportDiagnosticBundleWithSnapshots(sess, filepath.Join(dir, "bundle.zip"), snapshots)
	if err != nil {
		t.Fatalf("ExportDiagnosticBundleWithSnapshots: %v", err)
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()

	files := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		files[f.Name] = string(b)
	}

	summary := files["system-summary.json"]
	if !strings.Contains(summary, `"inFlightWorkers"`) || !strings.Contains(summary, `"acc-qq"`) || !strings.Contains(summary, `19500`) {
		t.Fatalf("expected system-summary.json to include inFlightWorkers snapshot, got:\n%s", summary)
	}
	rolling, ok := files["sync-rolling-redacted.log"]
	if !ok {
		t.Fatal("expected sync-rolling-redacted.log in diagnostic bundle")
	}
	if strings.Contains(rolling, "SECRET_ROLLING_TOKEN") {
		t.Fatalf("expected rolling sync log token to be redacted, got:\n%s", rolling)
	}
}
