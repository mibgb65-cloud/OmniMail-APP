package clients

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

type Source struct {
	ArchiveID   string `json:"archiveId"`
	ArchiveName string `json:"archiveName"`
	Name        string `json:"name"`
	ID          string `json:"id"`
	Client      string `json:"client"`
	Path        string `json:"path"`
	Email       string `json:"email"`
	Format      string `json:"format"`
	TotalFiles  int    `json:"totalFiles"`
	TotalBytes  int64  `json:"totalBytes"`
}

type Preview struct {
	ID      string   `json:"id"`
	Sources []Source `json:"sources"`
	Notices []string `json:"notices"`
}

type Catalog struct {
	Preview Preview
	Files   map[string][]File
}

func (s *scanner) notice(code string) {
	if !slices.Contains(s.result.Preview.Notices, code) {
		s.result.Preview.Notices = append(s.result.Preview.Notices, code)
	}
}

func (s *scanner) add(f File, dir folder, format string) {
	group := dir.account
	if group == "" {
		group = filepath.Dir(f.Path)
	}
	if f.Kind.OutlookStore() || f.Kind == FOX || (f.Kind == MBOX && dir.account == "") || dir.single {
		group = f.Path
	}
	key := dir.client + "\x00" + pathKey(group) + "\x00" + dir.email
	preview := &s.result.Preview
	index, ok := s.groups[key]
	if !ok {
		index = len(preview.Sources)
		s.groups[key] = index
		sum := sha256.Sum256([]byte(key))
		preview.Sources = append(preview.Sources, Source{
			ArchiveID: archiveID(group, f, dir),
			ID:        fmt.Sprintf("%x", sum[:16]), Client: dir.client, Path: group, Email: dir.email,
		})
	}
	source := &preview.Sources[index]
	if source.Format == "" {
		source.Format = format
	} else if !slices.Contains(strings.Split(source.Format, " · "), format) {
		source.Format += " · " + format
	}
	source.TotalFiles++
	source.TotalBytes += f.TotalSize()
	f.SubdirName = folderLabel(group, f, dir.client)
	s.result.Files[source.ID] = append(s.result.Files[source.ID], f)
}

// 同一地址在不同客户端的多份数据可共用归档，身份未知时按各自存储目录隔离。
func archiveID(group string, file File, dir folder) string {
	key := dir.email
	if key == "" {
		if dir.single && (file.Kind == EML || file.Kind == EMLX) {
			group = filepath.Dir(file.Path)
		}
		key = dir.client + "\x00" + pathKey(group)
	}
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("acc-import-%x", sum[:16])
}

// 同名归档附上最近的不同目录名，清单和进度使用一致的简短名称。
func nameSources(sources []Source) {
	groups := make(map[string][]*Source)
	for i := range sources {
		src := &sources[i]
		src.Name = filepath.Base(src.Path)
		if src.Email != "" && src.Format != "PST" && src.Format != "OST" && src.Format != "FOX" {
			src.Name = src.Email
		}
		key := src.Client + "\x00" + strings.ToLower(src.Name)
		groups[key] = append(groups[key], src)
	}
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		parts := make([][]string, len(group))
		for i, src := range group {
			parts[i] = strings.Split(filepath.ToSlash(src.Path), "/")
			slices.Reverse(parts[i])
		}
		for depth := 0; ; depth++ {
			counts := make(map[string]int)
			for _, path := range parts {
				if depth < len(path) {
					counts[path[depth]]++
				}
			}
			if len(counts) == 0 {
				break
			}
			for i, src := range group {
				if depth < len(parts[i]) && counts[parts[i][depth]] == 1 {
					src.Name = parts[i][depth] + " · " + src.Name
					parts[i] = nil
				}
			}
		}
	}
	for i := range sources {
		src := &sources[i]
		src.ArchiveName = src.Email
		if src.Email == "" {
			src.ArchiveName = src.Name
			if src.Format == "EML" && strings.EqualFold(filepath.Ext(src.Path), ".eml") || src.Format == "EMLX" && strings.EqualFold(filepath.Ext(src.Path), ".emlx") {
				src.ArchiveName = filepath.Base(filepath.Dir(src.Path))
			}
			if src.Client != "" {
				src.ArchiveName = src.Client + " · " + src.ArchiveName
			}
		}
	}
}

func folderLabel(group string, file File, client string) string {
	if file.Kind.OutlookStore() || file.Kind == FoxCache || file.Kind == MasterDB || group == file.Path {
		return ""
	}
	// 单独选择 Apple Mail 的邮件箱目录时，目录本身就是第一层文件夹。
	if client == apple && strings.EqualFold(filepath.Ext(group), ".mbox") {
		group = filepath.Dir(group)
	}
	rel, _ := filepath.Rel(group, filepath.Dir(file.Path))
	var labels []string
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "." || part == "cur" || part == "new" {
			continue
		}
		if client == apple && !strings.HasSuffix(strings.ToLower(part), ".mbox") {
			continue
		}
		if file.Maildir && strings.HasPrefix(part, ".") && !strings.HasSuffix(part, ".sbd") {
			part = strings.ReplaceAll(strings.TrimPrefix(part, "."), ".", "/")
		}
		if ext := filepath.Ext(part); strings.EqualFold(ext, ".mbox") || strings.EqualFold(ext, ".sbd") {
			part = strings.TrimSuffix(part, ext)
		}
		labels = append(labels, part)
	}
	if file.Kind == MBOX && client != apple || file.Kind == BOX {
		name := filepath.Base(file.Path)
		if _, ok := ByExtension(name); ok || file.Kind == BOX {
			name = strings.TrimSuffix(name, filepath.Ext(name))
		}
		labels = append(labels, name)
	}
	return strings.Join(labels, "/")
}
