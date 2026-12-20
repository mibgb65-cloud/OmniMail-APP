package services

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/contacts"
	"omnimail/internal/mailproto"
)

func exportFixture(t *testing.T) (*ContactService, string, string) {
	t.Helper()
	svc, sess := directoryFixture(t)
	first, err := contacts.SaveContact(sess.DB, contacts.ContactItemDTO{Name: "甲", Email: "alpha@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contacts.SaveContact(sess.DB, contacts.ContactItemDTO{Name: "乙", Email: "beta@example.test"}); err != nil {
		t.Fatal(err)
	}
	return svc, sess.ProfileDir, first.ID
}

func TestExportVCardCancelAndNoTargetPreserveExistingFile(t *testing.T) {
	svc, profileDir, _ := exportFixture(t)
	exports := filepath.Join(profileDir, "exports")
	if err := os.MkdirAll(exports, 0o700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(exports, "contacts-"+time.Now().Format("20060102")+".vcf")
	if err := os.WriteFile(sentinel, []byte("keep-me"), 0o600); err != nil {
		t.Fatal(err)
	}
	checkSentinel := func(label string) {
		t.Helper()
		data, err := os.ReadFile(sentinel)
		if err != nil || string(data) != "keep-me" {
			t.Fatalf("%s: 已有哨兵文件被改写：%q %v", label, data, err)
		}
	}
	cases := []struct {
		label string
		pick  func(string) (string, error)
	}{
		{"无窗口无目标", nil},
		{"空目标", func(string) (string, error) { return "   ", nil }},
		{"取消对话框", func(string) (string, error) { return "", errors.New("cancelled by user") }},
		{"包装取消错误", func(string) (string, error) { return "", fmt.Errorf("dialog: %w", errors.New("cancelled by user")) }},
	}
	for _, tc := range cases {
		svc.exportTarget = tc.pick
		path, err := svc.ExportVCard(nil)
		if err != nil || path != "" {
			t.Fatalf("%s 不应报成功或写入：path=%q err=%v", tc.label, path, err)
		}
		checkSentinel(tc.label)
	}
	svc.exportTarget = func(string) (string, error) { return "", errors.New("disk unavailable") }
	if path, err := svc.ExportVCard(nil); err == nil || path != "" {
		t.Fatalf("真实对话框错误未返回：path=%q err=%v", path, err)
	}
	checkSentinel("真实错误")
	entries, err := os.ReadDir(exports)
	if err != nil || len(entries) != 1 {
		t.Fatalf("取消或错误路径留下了额外文件：%v %v", entries, err)
	}
}

func TestExportVCardExplicitTargetWritesSelectedContacts(t *testing.T) {
	svc, _, firstID := exportFixture(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "chosen.vcf")
	svc.exportTarget = func(name string) (string, error) {
		if !strings.HasPrefix(name, "contacts-") || !strings.HasSuffix(name, ".vcf") {
			t.Fatalf("默认文件名异常：%q", name)
		}
		return "  " + target + "  ", nil
	}
	path, err := svc.ExportVCard([]string{firstID})
	if err != nil || path != target {
		t.Fatalf("显式选址导出失败：path=%q err=%v", path, err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "alpha@example.test") || strings.Contains(string(data), "beta@example.test") {
		t.Fatalf("导出内容或指定 ID 过滤错误：%s", data)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "chosen.vcf" {
		t.Fatalf("导出残留临时文件：%v %v", entries, err)
	}
	// 目标目录不存在时返回真实错误且不创建目录或文件。
	missing := filepath.Join(dir, "missing", "out.vcf")
	svc.exportTarget = func(string) (string, error) { return missing, nil }
	if path, err := svc.ExportVCard(nil); err == nil || path != "" {
		t.Fatalf("写入失败未返回错误：path=%q err=%v", path, err)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("失败路径不应创建文件：%v", err)
	}
}

func TestExportDoesNotRelaxOutgoingRecipientValidation(t *testing.T) {
	if mailproto.IsValidEmailAddress("legacy@@bad") || mailproto.IsValidEmailAddress("one\x00two@example.test") {
		t.Fatal("发信边界仍必须拒绝历史异常邮箱")
	}
	if _, _, _, err := mailproto.ValidateOutgoingRecipients([]string{"legacy@@bad"}, nil, nil); err == nil {
		t.Fatal("发信入队校验不应接受历史异常地址")
	}
}
