package clients

import (
	"context"
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type scanner struct {
	result  Catalog
	groups  map[string]int
	seen    map[string]bool
	partial map[string]bool
}

// Scan 只返回来源级别的摘要。文件清单由当前工作空间持有，前端只能选择其中的来源。
func Scan(ctx context.Context, roots []Root) (*Catalog, error) {
	s := scanner{
		result: Catalog{Preview: Preview{ID: rand.Text()}, Files: make(map[string][]File)},
		groups: make(map[string]int), seen: make(map[string]bool), partial: make(map[string]bool),
	}
	for _, root := range roots {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !filepath.IsAbs(root.Path) || (root.Client != "" && !isFixedPath(root.Path)) {
			continue
		}
		path := filepath.Clean(root.Path)
		info, err := os.Lstat(path)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) || root.Client == "" {
				s.notice("unreadable")
			}
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || root.Client != "" && !info.IsDir() {
			continue
		}
		actual, err := filepath.EvalSymlinks(path)
		if err != nil {
			s.notice("unreadable")
			continue
		}
		if root.Client != "" && !isFixedPath(actual) {
			continue
		}
		if info.IsDir() {
			s.walk(ctx, actual, actual, folder{client: root.Client, outlookOnly: root.Client == outlook}, 0)
		} else if info.Mode().IsRegular() {
			parent := filepath.Dir(actual)
			dir := folder{single: true}
			dir.identify(parent, nil)
			s.collect(parent, actual, fs.FileInfoToDirEntry(info), dir)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(s.partial) > 0 {
		s.notice("partial")
	}
	nameSources(s.result.Preview.Sources)
	return &s.result, nil
}

func (s *scanner) walk(ctx context.Context, root, path string, dir folder, depth int) {
	if depth > 80 {
		s.notice("incomplete")
		return
	}
	key := pathKey(path)
	if dir.outlookOnly {
		// 用户后续主动添加同一目录时，还要能发现非 Outlook 存档。
		key = "outlook\x00" + key
	}
	if s.seen[key] {
		return
	}
	s.seen[key] = true
	entries, err := os.ReadDir(path)
	if err != nil {
		s.notice("unreadable")
		return
	}
	if dir.outlookOnly {
		dir.identify(path, nil)
	} else {
		dir.identify(path, entries)
	}
	if appleVersion.MatchString(filepath.Base(path)) && (dir.client == apple || strings.EqualFold(filepath.Base(filepath.Dir(path)), "Mail")) {
		dir.client = apple
		dir.servers = appleAddresses(path)
	}
	if dir.client == mailMaster {
		s.mailMasterStore(root, path, entries, dir)
	}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		name := entry.Name()
		next := filepath.Join(path, name)
		if entry.IsDir() {
			if !dir.ignore(name) {
				s.walk(ctx, root, next, dir, depth+1)
			}
		} else if entry.Type().IsRegular() && !strings.HasPrefix(name, ".") {
			s.collect(root, next, entry, dir)
		}
	}
}

func (s *scanner) collect(root, path string, entry fs.DirEntry, dir folder) {
	key := pathKey(path)
	if s.seen[key] {
		return
	}
	kind, format := s.classify(path, &dir)
	if kind == "" {
		return
	}
	info, err := entry.Info()
	if err != nil {
		s.notice("unreadable")
		return
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return
	}
	if kind.OutlookStore() || kind == FOX || kind == MBOX && (dir.account == "" || dir.single) {
		stem := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		// 经典 Outlook 的缓存文件可在地址后附加配置名称，如“地址 - 配置.ost”。
		if kind.OutlookStore() && strings.Count(stem, "@") == 1 {
			stem, _, _ = strings.Cut(stem, " - ")
		}
		if email := addressFromName(stem); email != "" {
			if dir.email != "" && dir.email != email {
				email = ""
			}
			dir.email = email
		}
	}
	f := File{Root: root, Path: path, Kind: kind, SizeBytes: info.Size(), ModTime: info.ModTime(), Thunderbird: dir.client == thunderbird, Maildir: format == "Maildir"}
	if kind == FoxCache {
		f.FoxKey = dir.foxKey
		if dir.foxIndex != nil {
			if id := foxIndexID(dir.account, path); id != 0 {
				f.FoxIndex, f.FoxID = dir.foxIndex, id
				dir.foxIndex.Active[id] = true
			}
		}
	}
	if kind == EMLX && strings.HasSuffix(strings.ToLower(path), ".partial.emlx") {
		f.AppleParts = appleParts(f)
		if len(f.AppleParts) == 0 {
			s.partial[key] = true
			return
		}
		delete(s.partial, key)
	}
	if kind == BOX {
		f.Index = pairedIndex(f)
		if f.Index == nil {
			s.notice("foxmail")
			return
		}
	}
	s.seen[key] = true
	s.add(f, dir, format)
}
