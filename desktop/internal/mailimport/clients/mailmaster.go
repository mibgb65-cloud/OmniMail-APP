package clients

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// 元数据与正文必须属于同一账户目录。记录 WAL 的版本，供导入时取得一致快照。
type DatabasePair struct {
	Metadata, Content File
	Logs              []File
}

func attachmentDir(name string) bool {
	switch strings.ToLower(name) {
	case "attachments", "attachment", "attach", "mailattachment":
		return true
	}
	return false
}

func (s *scanner) mailMasterStore(root, path string, entries []fs.DirEntry, dir folder) {
	var pair DatabasePair
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		name := strings.ToLower(entry.Name())
		if name != "mail.db" && name != "content.db" && name != "mail.db-wal" && name != "content.db-wal" {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			continue
		}
		file := File{Root: root, Path: filepath.Join(path, entry.Name()), Kind: MasterDB, SizeBytes: info.Size(), ModTime: info.ModTime()}
		switch name {
		case "mail.db":
			pair.Metadata = file
		case "content.db":
			pair.Content = file
		default:
			pair.Logs = append(pair.Logs, file)
		}
	}
	if pair.Metadata.Path == "" && pair.Content.Path == "" {
		return
	}
	if !sqliteStore(pair.Metadata) || !sqliteStore(pair.Content) {
		s.notice("mailmaster")
		return
	}
	source := pair.Metadata
	source.Cache = &pair
	dir.account = path
	s.add(source, dir, "MailDB")
}

func sqliteStore(file File) bool {
	if file.SizeBytes < 100 {
		return false
	}
	handle, err := os.OpenInRoot(filepath.Dir(file.Path), filepath.Base(file.Path))
	if err != nil {
		return false
	}
	defer handle.Close()
	var head [16]byte
	_, err = handle.ReadAt(head[:], 0)
	return err == nil && string(head[:]) == "SQLite format 3\x00"
}
