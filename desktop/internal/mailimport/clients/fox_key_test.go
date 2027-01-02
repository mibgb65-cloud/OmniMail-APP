package clients

import (
	"io"
	"path/filepath"
	"testing"
)

func TestFoxmailKeyFileBoundary(t *testing.T) {
	root := t.TempDir()
	put(t, root, "Foxmail 7.2/Storage/one@example.test/Mails/Index.key", "0123456789abcdef")
	put(t, root, "Foxmail 7.2/Storage/one@example.test/Mails/0/1/32", "mail")
	put(t, root, "Foxmail 7.2/Storage/two@example.test/Mails/Index.key", "short")
	put(t, root, "Foxmail 7.2/Storage/two@example.test/Mails/0/1/33", "mail")
	// Scan 会先解析根目录符号链接再遍历，期望路径同样按规范化后的根目录拼接。
	keyRoot, err := filepath.EvalSymlinks(filepath.Clean(root))
	if err != nil {
		t.Fatal(err)
	}
	wantKey := filepath.Join(keyRoot, "Foxmail 7.2", "Storage", "one@example.test", "Mails", "Index.key")
	cat, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(cat.Preview.Sources) != 2 {
		t.Fatal(err, cat.Preview)
	}
	for _, src := range cat.Preview.Sources {
		if src.Client != foxmail || src.TotalFiles != 1 {
			t.Fatal(src)
		}
		f := cat.Files[src.ID][0]
		if src.Email != "one@example.test" {
			if f.FoxKey != nil {
				t.Fatal("长度错误的密钥不应加载")
			}
			continue
		}
		if f.FoxKey == nil || pathKey(f.FoxKey.Path) != pathKey(wantKey) {
			t.Fatal("未绑定账户密钥", f.FoxKey)
		}
		h, err := f.FoxKey.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(h)
		h.Close()
		if err != nil || string(got) != "0123456789abcdef" {
			t.Fatal("密钥读取错误", err)
		}
	}
}
