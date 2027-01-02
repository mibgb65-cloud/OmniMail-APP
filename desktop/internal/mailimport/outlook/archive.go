// Package outlook 只读遍历 Outlook 个人文件夹，把邮件还原为可归档的 MIME。
package outlook

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	pst "github.com/msilvoso/go-pst/v6/pkg"

	"omnimail/internal/apperr"
)

type Item struct {
	Path       string
	Index      int
	Folder     bool
	Skip       bool
	Raw        []byte
	Key        string
	Read       bool
	Incomplete bool
	Received   time.Time
	Err        error
}

type archive struct {
	ctx      context.Context
	visit    func(Item) error
	seen     map[pst.Identifier]bool
	maxBytes int64
}

var errDamaged = apperr.New(apperr.CodeInvalidInput, "Outlook 数据损坏或格式不受支持")

type source struct {
	ctx context.Context
	io.ReaderAt
}

func (s source) ReadAt(p []byte, offset int64) (int, error) {
	if err := s.ctx.Err(); err != nil {
		return 0, err
	}
	return s.ReaderAt.ReadAt(p, offset)
}

func Walk(ctx context.Context, filename string, maxBytes int64, visit func(Item) error) (err error) {
	f, err := os.Open(filename)
	if err != nil {
		return apperr.New(apperr.CodeInvalidInput, "Outlook 数据文件不可读取或正被占用")
	}
	defer f.Close()
	return WalkFile(ctx, f, maxBytes, visit)
}

func WalkFile(ctx context.Context, f *os.File, maxBytes int64, visit func(Item) error) (err error) {
	// 解析器遇到损坏的 B 树、块偏移或属性可能 panic，隔离到当前文件。
	defer func() {
		if recover() != nil {
			err = errDamaged
		}
	}()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 512 {
		return errDamaged
	}
	file, err := pst.New(source{ctx, f})
	if err != nil {
		return errDamaged
	}
	defer file.Cleanup()
	kind, err := file.GetContentType()
	if err != nil || (kind != pst.ContentTypePST && kind != pst.ContentTypeOST) {
		return errDamaged
	}
	root, err := file.GetRootFolder()
	if err != nil {
		return errDamaged
	}
	children, err := subfolders(root)
	if err != nil {
		return errDamaged
	}
	// 只取用户可见的 IPM_SUBTREE，跳过提醒、搜索、视图等内部目录。
	id := subtreeID(file)
	for _, child := range children {
		if child.Identifier == id {
			root = child
			break
		}
	}
	name := strings.TrimSuffix(filepath.Base(f.Name()), filepath.Ext(f.Name()))
	a := archive{ctx, visit, make(map[pst.Identifier]bool), maxBytes}
	return a.walk(root, segment("Outlook - "+name, root.Identifier), 0)
}

func subtreeID(file *pst.File) pst.Identifier {
	// PidTagIpmSubtreeEntryId 的最后四字节是文件夹 NID。旧版 PST 的默认 NID 为 0x8022。
	store, err := openNode(file, pst.IdentifierMessageStore)
	if err == nil {
		reader, err := store.PropertyContext.GetPropertyReader(0x35e0, store.LocalDescriptors)
		if err == nil && reader.Size() == 24 {
			var b [4]byte
			if _, err = reader.ReadAt(b[:], 20); err == nil {
				return pst.Identifier(binary.LittleEndian.Uint32(b[:]))
			}
		}
	}
	return 0x8022
}

func (a *archive) walk(folder pst.Folder, path string, depth int) error {
	if err := a.ctx.Err(); err != nil {
		return err
	}
	if folder.Identifier.GetType() != pst.IdentifierTypeNormalFolder {
		return nil
	}
	if a.seen[folder.Identifier] || depth > 64 || len(path) > 4096 {
		return a.visit(Item{Path: path, Err: apperr.New(apperr.CodeInvalidInput, "Outlook 文件夹层级异常或路径过长")})
	}
	a.seen[folder.Identifier] = true
	if err := a.visit(Item{Path: path, Folder: true}); err != nil {
		return err
	}
	if folder.MessageCount > 0 {
		if err := a.messages(folder, path); err != nil {
			return err
		}
	}
	children, err := subfolders(folder)
	if err != nil {
		return a.visit(Item{Path: path, Err: apperr.New(apperr.CodeInvalidInput, "无法读取 Outlook 子文件夹")})
	}
	names := map[string]bool{}
	for _, child := range children {
		name := segment(child.Name, child.Identifier)
		if names[strings.ToLower(name)] {
			name += fmt.Sprintf(" (%x)", child.Identifier)
		}
		names[strings.ToLower(name)] = true
		if err := a.walk(child, path+"/"+name, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func segment(name string, id pst.Identifier) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		switch r {
		case '/':
			return '／'
		case '\\':
			return '＼'
		case '%':
			return '％'
		case '*':
			return '＊'
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" || name == "." || name == ".." {
		return fmt.Sprintf("未命名文件夹 %x", id)
	}
	if runes := []rune(name); len(runes) > 100 {
		return string(runes[:86]) + fmt.Sprintf(" (%x)", id)
	}
	return name
}
