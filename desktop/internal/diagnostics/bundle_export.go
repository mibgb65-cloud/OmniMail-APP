package diagnostics

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/syncer"
)

// ExportDiagnosticBundle 导出严格脱敏的 .zip 诊断包（绝不打包 secrets.vault 或邮件正文）。
func ExportDiagnosticBundle(sess *profilemgr.Session, outZipPath string) (string, error) {
	return ExportDiagnosticBundleWithSnapshots(sess, outZipPath, nil)
}

// ExportDiagnosticBundleWithSnapshots 导出附带后台同步实时飞行快照与脱敏滚动日志的 .zip 诊断包。
func ExportDiagnosticBundleWithSnapshots(
	sess *profilemgr.Session,
	outZipPath string,
	workers []syncer.WorkerSnapshot,
) (string, error) {
	if strings.TrimSpace(outZipPath) == "" {
		expDir := filepath.Join(sess.ProfileDir, "exports")
		_ = os.MkdirAll(expDir, 0o700)
		outZipPath = filepath.Join(expDir, fmt.Sprintf("omnimail-diag-%s.zip", time.Now().Format("20060102-150405")))
	}
	f, err := os.OpenFile(outZipPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	accs, _ := accounts.List(sess.DB, nil)
	type maskedAcc struct {
		ID       string `json:"accountId"`
		Provider string `json:"provider"`
		Masked   string `json:"maskedEmail"`
		Status   string `json:"status"`
		Error    string `json:"lastError"`
	}
	var mAccs []maskedAcc
	for _, a := range accs {
		mAccs = append(mAccs, maskedAcc{
			ID:       a.ID,
			Provider: a.Provider,
			Masked:   security.MaskEmail(a.Email),
			Status:   a.Status,
			Error:    security.RedactSensitive(a.LastError),
		})
	}
	sanitizedWorkers := make([]syncer.WorkerSnapshot, 0, len(workers))
	for _, snap := range workers {
		snap.Stage = security.RedactSensitive(snap.Stage)
		snap.CurrentMailbox = security.RedactSensitive(snap.CurrentMailbox)
		snap.Route = security.RedactSensitive(snap.Route)
		sanitizedWorkers = append(sanitizedWorkers, snap)
	}

	sysInfo, _ := json.MarshalIndent(map[string]any{
		"generatedAt":     time.Now().Format(time.RFC3339),
		"os":              runtime.GOOS,
		"arch":            runtime.GOARCH,
		"goVersion":       runtime.Version(),
		"wails":           "v3.1.0",
		"proxyHint":       connectionProxyHint(),
		"accounts":        mAccs,
		"inFlightWorkers": sanitizedWorkers,
		"storage":         GetStorageBreakdown(sess),
	}, "", "  ")
	if w, wErr := zw.Create("system-summary.json"); wErr == nil {
		_, _ = w.Write(sysInfo)
	}

	logs, _ := ListSyncLogs(sess.DB, SyncLogFilter{Limit: 500})
	if w, wErr := zw.Create("sync-logs-redacted.log"); wErr == nil {
		for _, l := range logs {
			line := fmt.Sprintf("[%s] [%s] [%s/%s] (%dms) %s | %s\n",
				l.TimeText, l.Level, l.Protocol, l.Stage, l.DurationMs,
				security.RedactSensitive(l.Message), security.RedactSensitive(l.Detail))
			_, _ = w.Write([]byte(line))
		}
	}
	appendRollingSyncLogsToZip(zw, sess.ProfileDir)

	if err := zw.Close(); err != nil {
		return "", err
	}
	return outZipPath, nil
}

func appendRollingSyncLogsToZip(zw *zip.Writer, profileDir string) {
	if zw == nil || profileDir == "" {
		return
	}
	logPath := filepath.Join(profileDir, "logs", "sync.log")
	raw, err := os.ReadFile(logPath)
	if err != nil || len(raw) == 0 {
		return
	}
	const maxRollingBytes = 1024 * 1024
	if len(raw) > maxRollingBytes {
		raw = raw[len(raw)-maxRollingBytes:]
	}
	w, err := zw.Create("sync-rolling-redacted.log")
	if err != nil {
		return
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		_, _ = w.Write([]byte(security.RedactSensitive(line) + "\n"))
	}
}
