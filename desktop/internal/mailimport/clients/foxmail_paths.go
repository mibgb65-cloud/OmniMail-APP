package clients

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func decodeConfig(data []byte) []byte {
	if !bytes.HasPrefix(data, []byte{0xff, 0xfe}) {
		return bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	}
	if len(data)%2 != 0 {
		return nil
	}
	values := make([]uint16, len(data)/2-1)
	for i := range values {
		values[i] = binary.LittleEndian.Uint16(data[2+i*2:])
	}
	return []byte(string(utf16.Decode(values)))
}

// FMStorage.list 每行指定一个账户目录，可指向本机其他盘符。只接受带邮件目录的账户，
// 不递归解析外部配置，也不读取账户凭据文件。
func foxmailRoots(roots []Root) []Root {
	var additional []Root
	seen := make(map[string]bool)
	for _, root := range roots {
		if root.Client != foxmail || !strings.EqualFold(filepath.Base(root.Path), "Storage") || !isFixedPath(root.Path) {
			continue
		}
		base := filepath.Dir(root.Path)
		if seen[pathKey(base)] {
			continue
		}
		seen[pathKey(base)] = true
		for _, path := range foxmailPaths(base) {
			if !seen[pathKey(path)] {
				additional = append(additional, Root{path, foxmail})
				seen[pathKey(path)] = true
			}
		}
	}
	return additional
}

func foxmailPaths(base string) []string {
	const limit = 512 << 10
	info, err := os.Lstat(filepath.Join(base, "FMStorage.list"))
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil
	}
	file, err := os.OpenInRoot(base, "FMStorage.list")
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) > limit {
		return nil
	}
	data = decodeConfig(data)
	if !utf8.Valid(data) {
		data, err = simplifiedchinese.GB18030.NewDecoder().Bytes(data)
		if err != nil {
			return nil
		}
	}
	var found []string
	for line := range strings.SplitSeq(string(data), "\n") {
		path := strings.Trim(strings.TrimSpace(line), "\"")
		path = filepath.FromSlash(strings.ReplaceAll(path, "\\", "/"))
		if path == "" || strings.HasPrefix(filepath.ToSlash(path), "//") {
			continue
		}
		if filepath.IsLocal(path) {
			path = filepath.Join(base, path)
		}
		path = filepath.Clean(path)
		if !filepath.IsAbs(path) || !isFixedPath(path) || addressFromName(filepath.Base(path)) == "" {
			continue
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil || pathKey(path) != pathKey(resolved) {
			continue
		}
		for _, dir := range []string{"Mails", "Mime"} {
			if info, err := os.Lstat(filepath.Join(path, dir)); err == nil && info.IsDir() {
				found = append(found, path)
				break
			}
		}
		if len(found) >= 1024 {
			break
		}
	}
	return found
}
