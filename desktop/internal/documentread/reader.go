package documentread

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// PageRequest 的偏移以 Unicode 字符计数，避免续读时切断中文。
type PageRequest struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

type Page struct {
	Format     string `json:"format"`
	Text       string `json:"text"`
	Offset     int    `json:"offset"`
	NextOffset int    `json:"nextOffset"`
	HasMore    bool   `json:"hasMore"`
	Warning    string `json:"warning,omitempty"`
}

var ErrUnsupported = errors.New("该格式需要使用原文件读取工具")
var errPageFull = errors.New("已读取当前页")

func Supported(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".csv", ".tsv", ".json", ".xml", ".yaml", ".yml", ".log", ".ics", ".vcf", ".html", ".htm", ".rtf", ".docx", ".docm", ".xlsx", ".xlsm", ".xls", ".doc", ".pptx", ".pptm", ".odt", ".ods", ".odp", ".pdf":
		return true
	}
	return false
}

func Read(ctx context.Context, name string, source io.ReaderAt, size int64, req PageRequest) (page Page, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("资料结构损坏，无法解析内容")
		}
	}()
	if size < 0 {
		return page, errors.New("资料大小无效")
	}
	if req.Offset < 0 || req.Limit < 0 || req.Limit > 32000 {
		return page, errors.New("读取偏移和长度无效，单次最多 32000 字符")
	}
	if req.Limit == 0 {
		req.Limit = 16000
	}
	sink := &textPage{ctx: ctx, offset: req.Offset, limit: req.Limit}
	source = contextReaderAt{ctx, source}
	ext := detectedExtension(name, source, size)
	switch ext {
	case ".pdf":
		err = readPDF(source, size, sink)
	case ".xlsx", ".xlsm":
		err = readSpreadsheet(source, size, sink)
	case ".xls":
		err = readLegacySpreadsheet(source, size, sink)
	case ".doc":
		err = readLegacyWord(source, sink)
	case ".docx", ".docm", ".pptx", ".pptm", ".odt", ".ods", ".odp":
		err = readOfficeXML(source, size, ext, sink)
	case ".rtf":
		err = readRTF(io.NewSectionReader(source, 0, size), sink)
	default:
		if !Supported("file" + ext) {
			return page, ErrUnsupported
		}
		err = readText(io.NewSectionReader(source, 0, size), ext, sink)
	}
	if err != nil && !errors.Is(err, errPageFull) {
		return page, fmt.Errorf("读取资料失败: %w", err)
	}
	page = Page{Format: strings.TrimPrefix(ext, "."), Text: sink.text.String(), Offset: req.Offset, HasMore: errors.Is(err, errPageFull)}
	if page.HasMore {
		page.NextOffset = req.Offset + sink.written
	}
	if !page.HasMore && sink.seen < req.Offset {
		return Page{}, errors.New("读取偏移超出资料内容")
	}
	if page.Text == "" && req.Offset == 0 {
		page.Warning = "文件没有可提取的文字，可能为扫描件或仅包含图片，可继续使用原文件读取工具。"
	}
	return page, nil
}

type contextReaderAt struct {
	ctx    context.Context
	source io.ReaderAt
}

func (r contextReaderAt) ReadAt(p []byte, offset int64) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.source.ReadAt(p, offset)
}

type textPage struct {
	ctx                          context.Context
	offset, limit, seen, written int
	text                         strings.Builder
}

func (p *textPage) append(s string) error {
	if err := p.ctx.Err(); err != nil {
		return err
	}
	for _, r := range s {
		if p.seen >= p.offset {
			if p.written == p.limit {
				return errPageFull
			}
			p.text.WriteRune(r)
			p.written++
		}
		p.seen++
	}
	return nil
}

// 邮件正文已由平台解码，避免正文开头的文件标识触发二次格式检测。
func TextPage(ctx context.Context, body string, req PageRequest) (Page, error) {
	if req.Offset < 0 || req.Limit < 0 || req.Limit > 32000 {
		return Page{}, errors.New("正文偏移或长度无效")
	}
	if req.Limit == 0 {
		req.Limit = 16000
	}
	sink := textPage{ctx: ctx, offset: req.Offset, limit: req.Limit}
	err := sink.append(body)
	if err != nil && !errors.Is(err, errPageFull) {
		return Page{}, err
	}
	if sink.seen < req.Offset {
		return Page{}, errors.New("读取偏移超出正文内容")
	}
	out := Page{Text: sink.text.String(), Offset: req.Offset, HasMore: errors.Is(err, errPageFull)}
	if out.HasMore {
		out.NextOffset = req.Offset + sink.written
	}
	return out, nil
}
