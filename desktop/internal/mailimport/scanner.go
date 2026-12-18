package mailimport

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
}

func addSingleFile(
	path string,
	info fs.FileInfo,
	subdir string,
	seen map[string]struct{},
	files *[]DiscoveredFile,
	summary *ScanSummary,
) bool {
	kind, ok := classifySourceFile(path)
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

func classifySourceFile(path string) (SourceKind, bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".pst":
		return SourcePST, true
	case ".eml":
		return SourceEML, true
	case ".mbox", ".mbx":
		return SourceMBOX, true
	default:
		return "", false
	}
}

func resolveRelativeSubdir(root, filePath string) string {
	rel, err := filepath.Rel(root, filepath.Dir(filePath))
	if err != nil || rel == "." || rel == "" {
		return ""
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	clean := make([]string, 0, len(parts))
	for _, seg := range parts {
		s := strings.TrimSpace(seg)
		if s == "" || s == "." || s == ".." {
			continue
		}
		clean = append(clean, s)
	}
	if len(clean) == 0 {
		return ""
	}
	return strings.Join(clean, "/")
}
