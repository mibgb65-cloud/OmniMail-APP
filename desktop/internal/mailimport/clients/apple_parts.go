package clients

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var partID = regexp.MustCompile("^[1-9][0-9]*(\\.[1-9][0-9]*)*$")

// Apple Mail 将已缓存的附件放在同级 Attachments/邮件编号/部件编号/。
// 只采用扫描范围内的唯一普通文件，不根据邮件正文里的文件名拼接路径。
func appleParts(file File) map[string]File {
	dir := filepath.Dir(file.Path)
	if filepath.Base(dir) != "Messages" {
		return nil
	}
	id, _, _ := strings.Cut(filepath.Base(file.Path), ".")
	if !numericName(id) {
		return nil
	}
	parts := make(map[string]File)
	parent := filepath.Join(filepath.Dir(dir), "Attachments", id)
	entries := readPartDirectory(file.Root, parent)
	for _, e := range entries {
		if !e.IsDir() || !partID.MatchString(e.Name()) {
			continue
		}
		sub := filepath.Join(parent, e.Name())
		var part File
		for _, child := range readPartDirectory(file.Root, sub) {
			if strings.HasPrefix(child.Name(), ".") {
				continue
			}
			info, err := child.Info()
			if part.Path != "" || err != nil || !info.Mode().IsRegular() || info.Size() <= 0 {
				part = File{}
				break
			}
			part = File{Path: filepath.Join(sub, child.Name()), Root: file.Root, SizeBytes: info.Size(), ModTime: info.ModTime()}
		}
		if part.Path != "" {
			parts[e.Name()] = part
		}
	}
	return parts
}

func readPartDirectory(root, path string) []os.DirEntry {
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil
	}
	actual, err := filepath.EvalSymlinks(path)
	if err != nil || pathKey(actual) != pathKey(path) {
		return nil
	}
	dir, err := os.OpenInRoot(root, rel)
	if err != nil {
		return nil
	}
	defer dir.Close()
	entries, err := dir.ReadDir(4097)
	if err != nil || len(entries) > 4096 {
		return nil
	}
	return entries
}
