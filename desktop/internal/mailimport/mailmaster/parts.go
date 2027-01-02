package mailmaster

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// 5.x 把附件编号保存为 \xx\编号，相对于该账户的 parts 目录。
// 由当前行的主键重建相对路径，拒绝指向其他记录、账户或系统文件的路径。
func (a attachment) relativePath(root string) (string, error) {
	path := strings.ReplaceAll(a.path, "\\", "/")
	if filepath.IsAbs(filepath.FromSlash(path)) {
		rel, err := filepath.Rel(root, filepath.FromSlash(path))
		if err == nil && filepath.IsLocal(rel) {
			path = filepath.ToSlash(rel)
		}
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(strings.ToLower(path), "parts/") {
		want := fmt.Sprintf("/%02x/%d", a.id%256, a.id)
		if a.id <= 0 || (!strings.EqualFold(path, want) && !strings.EqualFold(path, "parts"+want)) {
			return "", errAttachment
		}
		if strings.HasPrefix(path, "/") {
			path = "parts" + path
		}
		return filepath.FromSlash(path), nil
	}
	first, _, _ := strings.Cut(path, "/")
	switch strings.ToLower(first) {
	case "attachments", "attachment", "attach", "mailattachment":
		if filepath.IsLocal(path) && !strings.ContainsAny(path, ":\x00") && filepath.ToSlash(filepath.Clean(path)) == path {
			return filepath.FromSlash(path), nil
		}
	}
	return "", errAttachment
}

// 传输大小可能包含 Base64 和换行，磁盘上则保存解码后的文件。
func (a attachment) complete(size int64) bool {
	if a.size < 0 || a.transferred != nil && *a.transferred != a.size {
		return false
	}
	if a.size == 0 || a.size == size {
		return true
	}
	if !strings.EqualFold(a.encoding, "base64") || a.transferred == nil {
		return false
	}
	encoded := (size + 2) / 3 * 4
	for _, width := range []int64{76, 72} {
		lines := (encoded - 1) / width
		switch a.size - encoded - lines*2 {
		case 0, 2, 4:
			return true
		}
	}
	return false
}

func (s *store) readAttachment(a attachment, limit int64) ([]byte, error) {
	if a.path == "" {
		return nil, nil
	}
	path, err := a.relativePath(s.root)
	if err != nil {
		return nil, err
	}
	full := filepath.Join(s.root, path)
	actual, err := filepath.EvalSymlinks(full)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || actual != full {
		return nil, errAttachment
	}
	info, err := os.Lstat(full)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errAttachment
	}
	if info.Size() <= 0 || info.Size() > limit || !a.complete(info.Size()) {
		return nil, nil
	}
	file, err := os.OpenInRoot(s.root, path)
	if err != nil {
		return nil, errAttachment
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, info.Size()+1))
	stat, statErr := file.Stat()
	if err != nil || statErr != nil || !os.SameFile(info, stat) || !stat.ModTime().Equal(info.ModTime()) || int64(len(data)) != info.Size() {
		return nil, errAttachment
	}
	return data, nil
}
