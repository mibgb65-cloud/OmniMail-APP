package clients

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFileOpenRejectsReplacedSymlink(t *testing.T) {
	root := t.TempDir()
	path := put(t, root, "mail.eml", "original")
	outside := put(t, t.TempDir(), "outside.eml", "original")
	cat, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(cat.Preview.Sources) != 1 {
		t.Fatal(err, cat.Preview)
	}
	file := cat.Files[cat.Preview.Sources[0].ID][0]
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Skip("当前环境不支持创建符号链接")
	}
	if _, err := file.Open(); !errors.Is(err, errChanged) {
		t.Fatalf("替换为越界符号链接后仍被打开: %v", err)
	}
}

func TestFileOpenRejectsReplacedDirectorySymlink(t *testing.T) {
	root := t.TempDir()
	put(t, root, "mailbox/mail.eml", "original")
	outside := t.TempDir()
	put(t, outside, "mail.eml", "original")
	cat, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(cat.Preview.Sources) != 1 {
		t.Fatal(err, cat.Preview)
	}
	file := cat.Files[cat.Preview.Sources[0].ID][0]
	dir := filepath.Dir(file.Path)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dir); err != nil {
		t.Skip("当前环境不支持创建符号链接")
	}
	if _, err := file.Open(); !errors.Is(err, errChanged) {
		t.Fatalf("替换父目录为越界符号链接后仍被打开: %v", err)
	}
}
