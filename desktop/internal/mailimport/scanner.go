package mailimport

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/clients"
)

// ScanPaths 递归扫描选中的文件或目录，收集所有 .eml、.mbox 和 .pst 邮件源并输出汇总统计。
func ScanPaths(ctx context.Context, rawPaths []string) ([]DiscoveredFile, ScanSummary, error) {
	seenFiles := make(map[string]struct{})
	seenSubdirs := make(map[string]struct{})
	var files []DiscoveredFile
	var summary ScanSummary
	summary.RootPaths = make([]string, 0, len(rawPaths))

	for _, raw := range rawPaths {
		if ctx != nil && ctx.Err() != nil {
			return nil, summary, ctx.Err()
		}
		clean := filepath.Clean(strings.TrimSpace(raw))
		if clean == "" || clean == "." {
			continue
		}
		info, err := os.Stat(clean)
		if err != nil {
			continue
		}
		summary.RootPaths = append(summary.RootPaths, clean)
		if !info.IsDir() {
			addSingleFile(clean, info, "", seenFiles, &files, &summary)
			continue
		}
		walkDirRoot(ctx, clean, seenFiles, seenSubdirs, &files, &summary)
	}

	summary.TotalFiles = len(files)
	summary.SubdirCount = len(seenSubdirs)
	if len(seenSubdirs) > 0 {
		names := make([]string, 0, len(seenSubdirs))
		for k := range seenSubdirs {
			names = append(names, k)
		}
		sort.Strings(names)
		if len(names) > 8 {
			names = names[:8]
		}
		summary.SampleSubdirs = names
	}
	return files, summary, nil
}

func walkDirRoot(
	ctx context.Context,
	root string,
	seenFiles map[string]struct{},
	seenSubdirs map[string]struct{},
	files *[]DiscoveredFile,
	summary *ScanSummary,
) {
	start := len(*files)
	parents := map[string]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || name == "__MACOSX") {
				return filepath.SkipDir
			}
			if ext := filepath.Ext(name); filepath.Dir(p) == root && strings.EqualFold(ext, ".sbd") {
				parent := strings.TrimSuffix(name, ext)
				parents[strings.ToLower(parent)] = parent
			}
			return nil
		}
		// 忽略符号链接，防止循环递归或意外越界读取
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.IsDir() {
			return nil
		}
		subdir := resolveRelativeSubdir(root, p)
		if addSingleFile(p, info, subdir, seenFiles, files, summary) && subdir != "" {
			seenSubdirs[subdir] = struct{}{}
		}
		return nil
	})
	// 同一层的邮件箱和同名 .sbd 目录分别保存父文件夹内的邮件与子文件夹。
	if len(parents) == 0 {
		return
	}
	for i := start; i < len(*files); i++ {
		file := &(*files)[i]
		if file.Kind == SourceMBOX && file.SubdirName == "" {
			name := strings.TrimSuffix(filepath.Base(file.Path), filepath.Ext(file.Path))
			if parent := parents[strings.ToLower(name)]; parent != "" {
				file.SubdirName = parent
				seenSubdirs[parent] = struct{}{}
			}
		}
	}
}

func addSingleFile(
	path string,
	info fs.FileInfo,
	subdir string,
	seen map[string]struct{},
	files *[]DiscoveredFile,
	summary *ScanSummary,
) bool {
	kind, ok := clients.ByExtension(path)
	if !ok || !info.Mode().IsRegular() {
		summary.UnsupportedSkip++
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	key := strings.ToLower(abs)
	if _, dup := seen[key]; dup {
		return false
	}
	seen[key] = struct{}{}
	*files = append(*files, DiscoveredFile{
		Path:       abs,
		Kind:       kind,
		SizeBytes:  info.Size(),
		ModTime:    info.ModTime(),
		SubdirName: subdir,
	})
	summary.TotalBytes += info.Size()
	switch kind {
	case SourcePST:
		summary.PSTCount++
	case SourceEML:
		summary.EMLCount++
	case SourceMBOX:
		summary.MBOXCount++
	}
	return true
}

// 选择整个目录时，只保留能识别的邮件根目录。备份目录名不作为额外的父级。
func resolveRelativeSubdir(root, filePath string) string {
	rel, err := filepath.Rel(root, filepath.Dir(filePath))
	if err != nil || !filepath.IsLocal(rel) {
		return ""
	}
	var parts []string
	base := filepath.Base(root)
	if importpath.Role(base) != "" || strings.EqualFold(filepath.Ext(base), ".sbd") {
		parts = append(parts, base)
	}
	if rel != "." {
		parts = append(parts, strings.Split(filepath.ToSlash(rel), "/")...)
	}
	if len(parts) == 0 {
		return ""
	}
	// Thunderbird 用同名的 .sbd 目录保存下级邮件箱。其内部的 Sent 等仍是子目录。
	nested := strings.EqualFold(filepath.Ext(parts[len(parts)-1]), ".sbd")
	for i, part := range parts {
		if ext := filepath.Ext(part); strings.EqualFold(ext, ".sbd") || strings.EqualFold(ext, ".mbox") {
			part = strings.TrimSuffix(part, ext)
		}
		parts[i] = strings.TrimSpace(part)
	}
	if kind, _ := clients.ByExtension(filePath); kind == SourceMBOX {
		name := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		parent := parts[len(parts)-1]
		role := importpath.Role(name)
		if nested || importpath.POPContainer(parent) || (role != "" && role != importpath.Role(parent)) {
			parts = append(parts, name)
		}
	}
	return strings.Join(parts, "/")
}
