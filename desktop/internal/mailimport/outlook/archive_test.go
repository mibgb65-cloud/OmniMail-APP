package outlook

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/mailproto"
)

func TestBadArchiveAndSafeFolderNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.PST")
	if err := os.WriteFile(path, make([]byte, 4096), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Walk(t.Context(), path, 100<<20, func(Item) error { t.Fatal("损坏归档不能创建目录"); return nil }); !errors.Is(err, errDamaged) {
		t.Fatal(err)
	}
	if got := segment(" 一/二\\三\x00*% ", 2); got != "一／二＼三＊％" {
		t.Fatal(got)
	}
}

// java-libpst 的公开 Outlook 2013 样本包含 4K 页和压缩块。
func TestOSTSample(t *testing.T) {
	path := os.Getenv("OMNIMAIL_OST_SAMPLE")
	if path == "" {
		t.Skip("未提供 OST 样例")
	}
	var folders, total, failed, skipped int
	err := Walk(t.Context(), path, 100<<20, func(item Item) error {
		switch {
		case item.Err != nil:
			failed++
			t.Log(item.Err)
		case item.Folder:
			folders++
		case item.Skip:
			skipped++
		default:
			mail, err := mailproto.ParseRawMessage(item.Raw)
			if err != nil || mail.RFCMessageID == "" || mail.BodyText == "" && mail.BodyHTML == "" {
				t.Error("OST 邮件未还原")
			}
			total++
		}
		return nil
	})
	if err != nil || total != 3 || failed != 0 || folders < 2 {
		t.Fatalf("OST 样例 folders=%d mails=%d failed=%d skipped=%d %v", folders, total, failed, skipped, err)
	}
}

// 可选的真实归档集成测试，使用 go-pst 模块自带样本，仓库不保存任何邮件数据。
func TestSampleArchives(t *testing.T) {
	dir := os.Getenv("OMNIMAIL_PST_SAMPLES")
	if dir == "" {
		t.Skip("未提供 go-pst 样例目录")
	}
	for _, tc := range []struct {
		name               string
		count, attachments int
	}{{"support", 17, 2}, {"32-bit", 0, 0}, {"enron", 2178, 168}} {
		t.Run(tc.name, func(t *testing.T) {
			source := filepath.Join(dir, tc.name+".pst")
			folders := map[string]bool{}
			mails, attachments, errorsSeen, missing, dates, skipped := 0, 0, 0, 0, 0, 0
			err := Walk(t.Context(), source, 100<<20, func(item Item) error {
				switch {
				case item.Err != nil:
					errorsSeen++
					if errorsSeen < 4 {
						t.Errorf("item %d: %v", item.Index, item.Err)
					}
				case item.Folder:
					if i := strings.LastIndexByte(item.Path, '/'); i >= 0 && !folders[item.Path[:i]] {
						t.Fatal("目录缺少父节点")
					}
					folders[item.Path] = true
				case item.Skip:
					skipped++
				default:
					parsed, err := mailproto.ParseRawMessage(item.Raw)
					if err != nil || parsed.RFCMessageID == "" || item.Key == "" || !folders[item.Path] {
						t.Fatal("邮件转换失败")
					}
					if item.Received.IsZero() {
						dates++
					}
					if parsed.BodyHTML == "" && parsed.BodyText == "" {
						missing++
					}
					attachments += len(parsed.Attachments)
					mails++
				}
				return nil
			})
			t.Logf("folders=%d mails=%d attachments=%d failures=%d missing=%d missingDates=%d skipped=%d", len(folders), mails, attachments, errorsSeen, missing, dates, skipped)
			if err != nil || mails != tc.count || attachments != tc.attachments || len(folders) == 0 || errorsSeen != 0 || dates > 0 || (tc.name == "support" && missing != 0) {
				t.Fatal("样本不匹配", err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if err = Walk(ctx, source, 100<<20, func(Item) error { cancel(); return ctx.Err() }); !errors.Is(err, context.Canceled) {
				t.Fatal("取消失败", err)
			}
		})
	}
}
