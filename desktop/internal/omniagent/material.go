package omniagent

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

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
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() > 32<<20 {
		return "", ErrScope
	}
	hash := sha256.New()
	for amount := info.Size(); amount > 0; {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, err := io.CopyN(hash, f, min(amount, 256<<10))
		if err != nil {
			return "", ErrScope
		}
		amount -= n
	}
	after, err := f.Stat()
	if err != nil || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return "", ErrScope
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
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
