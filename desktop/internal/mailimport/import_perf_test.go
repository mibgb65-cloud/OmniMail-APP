package mailimport

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/storage"
)

func perfEML(i int) []byte {
	const boundary = "perf-boundary"
	subject := fmt.Sprintf("季度对账跟进 #%d", i%6)
	html := "<html><body><p>请核对第 " + fmt.Sprint(i) + " 期账单。</p>" +
		strings.Repeat("<p>详细说明和表格内容用于模拟真实邮件正文。</p>", 12) + "</body></html>"
	attach := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("attachment-payload-", 128)))
	var b strings.Builder
	fmt.Fprintf(&b, "Message-ID: <perf-%d@example.test>\r\nFrom: sender%d@example.test\r\nTo: me@example.test\r\n", i, i%8)
	if i%2 == 1 {
		fmt.Fprintf(&b, "In-Reply-To: <perf-%d@example.test>\r\nReferences: <perf-%d@example.test>\r\n", i-1, i-1)
	}
	date := time.Date(2024, 5, 1, 9, i, 0, 0, time.UTC).Format(time.RFC1123Z)
	fmt.Fprintf(&b, "Subject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\n", subject, date)
	fmt.Fprintf(&b, "Content-Type: multipart/mixed; boundary=%s\r\n\r\n", boundary)
	fmt.Fprintf(&b, "--%s\r\nContent-Type: text/html; charset=utf-8\r\n\r\n%s\r\n", boundary, html)
	fmt.Fprintf(&b, "--%s\r\nContent-Type: application/pdf; name=report.pdf\r\nContent-Disposition: attachment; filename=report.pdf\r\nContent-Transfer-Encoding: base64\r\n\r\n%s\r\n--%s--\r\n", boundary, attach, boundary)
	return []byte(b.String())
}

func BenchmarkImportSynthetic(b *testing.B) {
	const total = 80
	srcDir := b.TempDir()
	for i := 0; i < total; i++ {
		if err := os.WriteFile(filepath.Join(srcDir, fmt.Sprintf("mail-%03d.eml", i)), perfEML(i), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	var totalNs int64
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		profileDir, err := os.MkdirTemp(b.TempDir(), "profile")
		if err != nil {
			b.Fatal(err)
		}
		blobs := storage.NewBlobStore(profileDir)
		db, err := storage.OpenProfileDB(profileDir)
		if err != nil {
			b.Fatal(err)
		}
		acc, err := accounts.CreateLocalArchive(db, nil, accounts.CreateLocalArchiveRequest{Name: "性能测试"})
		if err != nil {
			b.Fatal(err)
		}
		start := time.Now()
		b.StartTimer()
		snap := RunImport(context.Background(), fmt.Sprintf("bench-%d", i), ImportRequest{
			AccountID: acc.ID, TargetFolder: "inbox", Paths: []string{srcDir},
			MarkAsRead: true, SkipDuplicates: true,
		}, RunDeps{DB: db, Blobs: blobs, AccountEmail: acc.Email, Workers: 4})
		elapsed := time.Since(start)
		b.StopTimer()
		if snap.Status != StatusCompleted || snap.ImportedCount != total || snap.FailedCount != 0 {
			b.Fatalf("导入失败: %+v", snap)
		}
		totalNs += elapsed.Nanoseconds()
		_ = storage.CheckpointAndClose(db)
		_ = os.RemoveAll(profileDir)
	}
	b.ReportMetric(float64(totalNs)/float64(b.N)/1e6, "ms/op")
	b.ReportMetric(float64(total*b.N)/(float64(totalNs)/1e9), "msgs/s")
}
