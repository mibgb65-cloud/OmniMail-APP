package documentread

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

func repeatCount(tag xml.StartElement, key string, limit int) int {
	count, _ := strconv.Atoi(attr(tag, key))
	return min(limit, max(1, count))
}

func (p *partReader) flushRow() error {
	if len(p.Pages) == 0 {
		return errPreviewInvalid
	}
	if p.odf {
		// ODF 会用重复空单元格填充到整张表的末尾。
		for len(p.row) > 0 && p.row[len(p.row)-1] == "" {
			p.row = p.row[:len(p.row)-1]
		}
		if len(p.row) == 0 && p.Kind == "sheet" {
			p.emptyRows = min(maxPreviewRows, p.emptyRows+p.rowRepeat)
			return nil
		}
	}
	if p.Kind == "sheet" {
		// 后面还有数据时才填充空行，保留行号并略过工作表尾部的空白区域。
		for p.emptyRows > 0 {
			if !p.addRow(nil) {
				return errPageFull
			}
			p.emptyRows--
		}
		for i := 0; i < p.rowRepeat; i++ {
			if !p.addRow(p.row) {
				return errPageFull
			}
		}
		return nil
	}
	for _, cell := range p.row {
		p.chars += utf8.RuneCountInString(cell)
		if p.chars > maxPreviewChars {
			return errPageFull
		}
	}
	p.cells += max(1, len(p.row))
	if p.cells > maxPreviewCells || len(p.table) >= maxPreviewRows {
		return errPageFull
	}
	p.table = append(p.table, p.row)
	return nil
}

func (p *partReader) picture(name string) error {
	if p.Kind == "sheet" || name == "" {
		return nil
	}
	file := p.files[strings.TrimPrefix(name, "./")]
	if file == nil {
		return nil
	}
	if file.UncompressedSize64 > 3<<20 || p.imageBytes+int(file.UncompressedSize64) > 6<<20 {
		p.Truncated = true
		return nil
	}
	r, err := file.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 3<<20))
	if err != nil {
		return err
	}
	p.imageBytes += len(data)
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 16000000 || p.pixels+cfg.Width*cfg.Height > 32000000 {
		p.Truncated = true
		return nil
	}
	p.pixels += cfg.Width * cfg.Height
	return p.appendBlock(PreviewBlock{Type: "image", Image: "data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(data)})
}
