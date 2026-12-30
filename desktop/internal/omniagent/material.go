package omniagent

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"omnimail/internal/agentupload"
	"omnimail/internal/config"
)

// 文件引用绑定内容指纹，覆盖保存或同名替换后必须重新选择文件。只在获得许可后将文字交给模型。
func knowledgeVersion(ctx context.Context, rootPath, id string) (string, error) {
	root, e := config.ValidateAgentKnowledgeDir(rootPath)
	if e != nil || root == "" || !filepath.IsLocal(id) || strings.Contains(id, ":") {
		return "", ErrScope
	}
	dir, e := os.OpenRoot(root)
	if e != nil {
		return "", ErrScope
	}
	defer dir.Close()
	f, e := dir.Open(id)
	if e != nil {
		return "", ErrScope
	}
	defer f.Close()
	return fileVersion(ctx, f)
}

func fileVersion(ctx context.Context, f *os.File) (string, error) {
	version, err := agentupload.FileVersion(ctx, f)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", ErrScope
	}
	return version, nil
}

func (rt Runtime) material(ctx context.Context, r *Run, ref string, src Source) (string, error) {
	if rt.ReadFile == nil {
		return "", ErrScope
	}
	expected := src.Version
	if src.Kind == "attachment" {
		expected = src.BlobHash
		if expected == "" {
			expected = r.Materials[ref]
		}
	}
	text, version, err := rt.ReadFile(ctx, src.Kind, src.ID, src.Account, expected)
	if err != nil || version == "" || expected != "" && version != expected {
		return "", ErrScope
	}
	if src.Kind == "attachment" {
		if r.Materials == nil {
			r.Materials = map[string]string{}
		}
		r.Materials[ref] = version
	}
	return text, nil
}
