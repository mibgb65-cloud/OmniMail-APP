package clients

import (
	"os"
	"path/filepath"
)

// 7.2 的邮件正文由账户级 16 字节密钥文件解密。只接受账户目录内固定位置的普通文件。
func foxKey(account string) *File {
	path := filepath.Join(account, "Mails", "Index.key")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 16 {
		return nil
	}
	actual, err := filepath.EvalSymlinks(path)
	if err != nil || pathKey(actual) != pathKey(path) {
		return nil
	}
	return &File{Path: path, Root: account, SizeBytes: info.Size(), ModTime: info.ModTime()}
}
