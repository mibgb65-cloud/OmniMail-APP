package services

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"omnimail/internal/config"
)

// 选择器只浏览绑定的资料库，用户明确选择并允许之前不提取文件内容。
func knowledgeReferences(ctx context.Context, dir, query string) []AgentReferenceOption {
	path, err := config.ValidateAgentKnowledgeDir(dir)
	if err != nil || path == "" {
		return nil
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil
	}
	defer root.Close()
	var out []AgentReferenceOption
	seen := 0
	_ = fs.WalkDir(root.FS(), ".", func(name string, item fs.DirEntry, err error) error {
		if ctx.Err() != nil || len(out) >= 10 || seen >= 2500 {
			return fs.SkipAll
		}
		seen++
		if err != nil || item.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if name != "." && strings.HasPrefix(item.Name(), ".") {
			if item.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if item.IsDir() || !strings.Contains(strings.ToLower(name), strings.ToLower(query)) {
			return nil
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".txt", ".md", ".pdf", ".docx", ".xlsx", ".pptx", ".csv", ".html", ".json":
			out = append(out, AgentReferenceOption{Kind: "knowledge", ID: name, Label: item.Name(), Detail: name})
		}
		return nil
	})
	return out
}
