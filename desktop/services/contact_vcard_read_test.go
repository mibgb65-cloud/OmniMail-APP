package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
)

func TestReadVCardFileIsBounded(t *testing.T) {
	dir := t.TempDir()
	okPath := filepath.Join(dir, "ok.vcf")
	if err := os.WriteFile(okPath, []byte("BEGIN:VCARD\nEND:VCARD\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := readVCardFile(okPath)
	if err != nil || !strings.Contains(string(raw), "BEGIN:VCARD") {
		t.Fatalf("正常文件读取失败：%q %v", raw, err)
	}
	bigPath := filepath.Join(dir, "big.vcf")
	big := strings.Repeat("x", contacts.MaxVCardImportBytes+1)
	if err := os.WriteFile(bigPath, []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readVCardFile(bigPath); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("超限文件应返回输入错误，实际：%v", err)
	}
}
