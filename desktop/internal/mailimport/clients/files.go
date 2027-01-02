// Package clients 识别本机客户端的邮件存储和导出目录，只读收集导入清单。
package clients

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

type Kind string

const (
	PST      Kind = "pst"
	OST      Kind = "ost"
	EML      Kind = "eml"
	MBOX     Kind = "mbox"
	EMLX     Kind = "emlx"
	FOX      Kind = "fox"
	BOX      Kind = "box"
	FoxCache Kind = "fox-cache"
	MasterDB Kind = "mailmaster"
)

type File struct {
	Path        string
	Kind        Kind
	SizeBytes   int64
	ModTime     time.Time
	SubdirName  string
	Thunderbird bool
	Maildir     bool
	Root        string // 客户端预览时确定的实际根目录。手动文件导入沿用原路径。
	Index       *File  // 旧式 Foxmail BOX 的配对索引。
	Cache       *DatabasePair
	FoxIndex    *FoxIndex
	FoxID       uint32
	FoxKey      *File
	AppleParts  map[string]File // 按 MIME 部件编号保存的 Apple Mail 外置附件。
}

func (f File) TotalSize() int64 {
	size := f.SizeBytes
	for _, part := range f.AppleParts {
		size += part.SizeBytes
	}
	if f.Cache != nil {
		size += f.Cache.Content.SizeBytes
		for _, log := range f.Cache.Logs {
			size += log.SizeBytes
		}
	}
	return size
}

func (k Kind) OutlookStore() bool { return k == PST || k == OST }

func ByExtension(path string) (Kind, bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pst":
		return PST, true
	case ".eml":
		return EML, true
	case ".mbox", ".mbx":
		return MBOX, true
	default:
		return "", false
	}
}

var errChanged = apperr.New(apperr.CodeInvalidInput, "文件已变更或不可读取，请重新扫描")

// Open 限制读取范围，并防止预览后新增或替换的文件被静默导入。
func (f File) Open() (*os.File, error) {
	if f.Root == "" {
		return os.Open(f.Path)
	}
	rel, err := filepath.Rel(f.Root, f.Path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, errChanged
	}
	// OpenInRoot 拒绝越界符号链接，下面的普通文件和同一文件校验会拦截替换后的链接。
	info, err := os.Lstat(f.Path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errChanged
	}
	file, err := os.OpenInRoot(f.Root, rel)
	if err != nil {
		return nil, errChanged
	}
	stat, err := file.Stat()
	if err != nil || !os.SameFile(info, stat) || stat.Size() != f.SizeBytes || !stat.ModTime().Equal(f.ModTime) {
		file.Close()
		return nil, errChanged
	}
	return file, nil
}
