package agentupload

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/documentread"
	"omnimail/internal/vision"
)

// 沿用 v50 表与目录名，避免已有工作空间的上传文件失效。
const (
	DirName       = "omni-uploads"
	MaxBytes      = 20 << 20
	MaxFiles      = 8
	MaxImages     = 4
	MaxText       = 32000
	ImageMaxPixel = 1600
)

var (
	ErrInvalid = errors.New("上传文件不可用")
	idPattern  = regexp.MustCompile(`^[a-f0-9]{32}$`)
)

type Image struct {
	MimeType string
	Data     []byte
}

func ValidateLimits(files, images int) error {
	if files > MaxFiles {
		return fmt.Errorf("单次最多添加 %d 个上传文件", MaxFiles)
	}
	if images > MaxImages {
		return fmt.Errorf("单次最多发送 %d 张图片", MaxImages)
	}
	return nil
}

func FileVersion(ctx context.Context, f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32<<20 {
		return "", ErrInvalid
	}
	hash := sha256.New()
	for amount := info.Size(); amount > 0; {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, err := io.CopyN(hash, f, min(amount, 256<<10))
		if err != nil {
			return "", ErrInvalid
		}
		amount -= n
	}
	after, err := f.Stat()
	if err != nil || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return "", ErrInvalid
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func Version(ctx context.Context, profileDir, id string, size int64) (string, error) {
	f, root, actual, err := open(ctx, profileDir, id, "")
	if err != nil {
		return "", err
	}
	defer f.Close()
	defer root.Close()
	if size < 0 || size > MaxBytes || actual != size {
		return "", ErrInvalid
	}
	return FileVersion(ctx, f)
}

func ReadText(ctx context.Context, profileDir, id, expected, name, mime string) (string, error) {
	f, root, size, err := open(ctx, profileDir, id, expected)
	if err != nil {
		return "", err
	}
	defer f.Close()
	defer root.Close()
	if strings.HasPrefix(mime, "image/") {
		return fmt.Sprintf("图片文件 %s（%d 字节），读取后随下一轮请求发送给模型。", name, size), nil
	}
	page, err := documentread.ReadProjected(ctx, name, f, size, documentread.PageRequest{Limit: MaxText}, ai.RedactOutgoingPrompt)
	if err != nil {
		return "", err
	}
	text := page.Text
	if text == "" {
		text = page.Warning
	} else if page.Warning != "" {
		text += "\n" + page.Warning
	}
	if text == "" {
		text = "文件没有可提取的文字。"
	}
	if page.HasMore {
		text += "\n[仅提供文件的部分内容]"
	}
	if !config.ValidAiText(text, 64000) {
		return "", ErrInvalid
	}
	return text, nil
}

func ReadImage(ctx context.Context, profileDir, id, expected string) (Image, error) {
	var out Image
	f, root, _, err := open(ctx, profileDir, id, expected)
	if err != nil {
		return out, err
	}
	defer f.Close()
	defer root.Close()
	img, err := vision.Render(f, nil, ImageMaxPixel)
	if err != nil {
		return out, err
	}
	data, err := base64.StdEncoding.DecodeString(img.Data)
	if err != nil {
		return out, ErrInvalid
	}
	return Image{MimeType: img.MimeType, Data: data}, nil
}

func open(ctx context.Context, profileDir, id, expected string) (*os.File, *os.Root, int64, error) {
	if profileDir == "" || !idPattern.MatchString(id) {
		return nil, nil, 0, ErrInvalid
	}
	root, err := os.OpenRoot(filepath.Join(profileDir, DirName))
	if err != nil {
		return nil, nil, 0, ErrInvalid
	}
	f, err := root.Open(id)
	if err != nil {
		_ = root.Close()
		return nil, nil, 0, ErrInvalid
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 0 || info.Size() > MaxBytes {
		_ = f.Close()
		_ = root.Close()
		return nil, nil, 0, ErrInvalid
	}
	if expected != "" {
		version, err := FileVersion(ctx, f)
		if err != nil || version != expected {
			_ = f.Close()
			_ = root.Close()
			return nil, nil, 0, ErrInvalid
		}
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			_ = f.Close()
			_ = root.Close()
			return nil, nil, 0, ErrInvalid
		}
	}
	return f, root, info.Size(), nil
}
