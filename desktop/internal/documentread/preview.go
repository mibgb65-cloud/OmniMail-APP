package documentread

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
)

// 预览与智能体的分段文字读取分别限流。预览结果只包含只读结构和经过校验的内嵌图。
const (
	MaxPreviewBytes = 48 << 20
	maxPreviewChars = 320000
	maxPreviewPages = 160
	maxPreviewCells = 40000
	maxPreviewCols  = 100
	maxPreviewRows  = 4000
)

var ErrPreviewLimit = errors.New("超出附件预览上限")
var errPreviewInvalid = errors.New("附件内容无效或已加密")

type Preview struct {
	Kind      string        `json:"kind"`
	Pages     []PreviewPage `json:"pages"`
	Truncated bool          `json:"truncated,omitempty"`
}

type PreviewPage struct {
	Name   string         `json:"name,omitempty"`
	Text   string         `json:"text,omitempty"`
	Blocks []PreviewBlock `json:"blocks,omitempty"`
	Rows   [][]string     `json:"rows,omitempty"`
}

type PreviewBlock struct {
	Type  string     `json:"type"`
	Text  string     `json:"text,omitempty"`
	Rows  [][]string `json:"rows,omitempty"`
	Image string     `json:"image,omitempty"`
}

func ReadPreview(ctx context.Context, name string, source io.ReaderAt, size int64) (out Preview, err error) {
	defer func() {
		if recover() != nil {
			out, err = Preview{}, errPreviewInvalid
		}
	}()
	if err := ctx.Err(); err != nil {
		return out, err
	}
	if size > MaxPreviewBytes {
		return out, ErrPreviewLimit
	}
	if size <= 0 {
		return out, errPreviewInvalid
	}
	source = contextReaderAt{ctx, source}
	ext := strings.ToLower(filepath.Ext(name))
	head := make([]byte, min(size, 512))
	if _, err = source.ReadAt(head, 0); err != nil {
		return out, err
	}
	if bytes.HasPrefix(bytes.TrimSpace(head), []byte("%PDF-")) {
		return Preview{Kind: "pdf"}, nil
	}
	if ext == ".pdf" {
		return out, errPreviewInvalid
	}
	if bytes.HasPrefix(head, []byte("PK\x03\x04")) || ext == ".zip" {
		return previewArchive(ctx, source, size, ext)
	}
	if bytes.HasPrefix(bytes.TrimSpace(head), []byte(`{\rtf`)) {
		ext = ".rtf"
	}
	if (ext == ".doc" || ext == ".xls") && bytes.HasPrefix(bytes.ToLower(bytes.TrimSpace(head)), []byte("<html")) {
		ext = ".html"
	}
	sink := &textPage{ctx: ctx, limit: maxPreviewChars}
	reader := io.NewSectionReader(source, 0, size)
	kind := "text"
	switch ext {
	case ".xls":
		return previewWorkbook(ctx, source, size, true)
	case ".doc":
		kind = "document"
		err = readLegacyWord(source, sink)
	case ".rtf":
		kind = "document"
		err = readRTF(reader, sink)
	case ".txt", ".log", ".json", ".yaml", ".yml", ".xml", ".ics", ".vcf", ".md", ".markdown", ".html", ".htm", ".csv", ".tsv", ".ini", ".toml", ".sql":
		if bytes.Contains(head, []byte{0}) && !bytes.HasPrefix(head, []byte{0xff, 0xfe}) && !bytes.HasPrefix(head, []byte{0xfe, 0xff}) {
			return out, errPreviewInvalid
		}
		err = readText(reader, ext, sink)
		if ext == ".md" || ext == ".markdown" {
			kind = "markdown"
		}
		if ext == ".html" || ext == ".htm" {
			kind = "document"
		}
	default:
		return out, ErrUnsupported
	}
	limited := errors.Is(err, errPageFull)
	if err != nil && !limited {
		return out, err
	}
	body := strings.ReplaceAll(sink.text.String(), "\r\n", "\n")
	if ext == ".csv" || ext == ".tsv" {
		return previewDelimited(ctx, body, ext, limited)
	}
	return Preview{Kind: kind, Pages: []PreviewPage{{Text: body}}, Truncated: limited}, nil
}
