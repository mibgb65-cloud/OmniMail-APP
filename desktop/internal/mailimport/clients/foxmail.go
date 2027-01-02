package clients

import (
	"os"
	"path/filepath"
	"strings"
)

const FoxArchiveHeader = "ARCF\x01\x00\x00\x00"

func isFoxArchive(path string) bool {
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return false
	}
	defer f.Close()
	var header [len(FoxArchiveHeader)]byte
	_, err = f.ReadAt(header[:], 0)
	return err == nil && string(header[:]) == FoxArchiveHeader
}

func hasFoxmailIndex(path string) bool {
	return pairedIndex(File{Path: path, Root: filepath.Dir(path)}) != nil
}

// Foxmail 7 按邮件编号分目录保存。仅识别 Mails 和 Mime 中的邮件单元。
func isFoxCache(account, path string) bool {
	rel, err := filepath.Rel(account, path)
	if err != nil || !filepath.IsLocal(rel) {
		return false
	}
	parts := strings.Split(strings.ToLower(filepath.ToSlash(rel)), "/")
	if len(parts) < 2 || (parts[0] != "mails" && parts[0] != "mime") {
		return false
	}
	name := parts[len(parts)-1]
	for _, part := range parts[1 : len(parts)-1] {
		if !numericName(part) {
			return false
		}
	}
	if parts[0] == "mime" && strings.HasSuffix(name, ".eml") {
		return true
	}
	switch filepath.Ext(name) {
	case ".mime", ".mail", ".eml", "":
		return numericName(strings.TrimSuffix(name, filepath.Ext(name)))
	}
	return false
}

func numericName(name string) bool {
	return name != "" && strings.Trim(name, "0123456789") == ""
}

// 仅支持同目录、同名且记录长度吻合的索引。不能通过索引推导其他文件路径。
func pairedIndex(file File) *File {
	stem := strings.TrimSuffix(file.Path, filepath.Ext(file.Path))
	for _, ext := range []string{".IND", ".ind", ".Ind"} {
		path := stem + ext
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() < 64+176 || (info.Size()-64)%176 != 0 {
			continue
		}
		return &File{Path: path, Root: file.Root, SizeBytes: info.Size(), ModTime: info.ModTime()}
	}
	return nil
}
