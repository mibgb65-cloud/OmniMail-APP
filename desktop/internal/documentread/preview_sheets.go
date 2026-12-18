package documentread

import (
	"context"
	"encoding/csv"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/shakinm/xlsReader/xls"
	"github.com/xuri/excelize/v2"
)

type sheetPreview struct {
	Preview
	cells, chars int
}

func (s *sheetPreview) addSheet(name string) bool {
	if len(s.Pages) >= maxPreviewPages || s.cells >= maxPreviewCells || s.chars >= maxPreviewChars {
		s.Truncated = true
		return false
	}
	if utf8.RuneCountInString(name) > 128 {
		name = string([]rune(name)[:128])
		s.Truncated = true
	}
	s.Pages = append(s.Pages, PreviewPage{Name: name})
	return true
}

func (s *sheetPreview) addRow(row []string) bool {
	page := &s.Pages[len(s.Pages)-1]
	if len(page.Rows) >= maxPreviewRows || s.cells >= maxPreviewCells || s.chars >= maxPreviewChars {
		s.Truncated = true
		return false
	}
	if n := min(maxPreviewCols, maxPreviewCells-s.cells); len(row) > n {
		row = row[:n]
		s.Truncated = true
	}
	values := make([]string, len(row))
	for i, value := range row {
		size := utf8.RuneCountInString(value)
		if limit := min(12000, maxPreviewChars-s.chars); size > limit {
			value = string([]rune(value)[:limit]) + "…"
			size = limit
			s.Truncated = true
		}
		s.chars += size
		values[i] = value
	}
	page.Rows = append(page.Rows, values)
	s.cells += max(1, len(values))
	return true
}

func previewDelimited(ctx context.Context, body, ext string, limited bool) (Preview, error) {
	s := sheetPreview{Preview: Preview{Kind: "sheet", Truncated: limited}}
	s.addSheet("")
	r := csv.NewReader(strings.NewReader(body))
	r.FieldsPerRecord = -1
	if ext == ".tsv" {
		r.Comma = '\t'
	} else {
		line, _, _ := strings.Cut(body, "\n")
		if strings.Count(line, ";") > strings.Count(line, ",") {
			r.Comma = ';'
		}
	}
	for {
		if err := ctx.Err(); err != nil {
			return Preview{}, err
		}
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			if limited {
				break
			}
			// 非标准分隔符或引号损坏时保留原文，避免错列。
			return Preview{Kind: "text", Pages: []PreviewPage{{Text: body}}}, nil
		}
		if !s.addRow(row) {
			break
		}
	}
	return s.Preview, nil
}

func previewWorkbook(ctx context.Context, src io.ReaderAt, size int64, legacy bool) (Preview, error) {
	s := sheetPreview{Preview: Preview{Kind: "sheet"}}
	reader := io.NewSectionReader(src, 0, size)
	if legacy {
		return s.readXLS(ctx, reader)
	}
	book, err := excelize.OpenReader(reader, excelize.Options{UnzipSizeLimit: maxPreviewExpanded, UnzipXMLSizeLimit: 8 << 20})
	if err != nil {
		return Preview{}, err
	}
	defer book.Close()
	for _, name := range book.GetSheetList() {
		if err := ctx.Err(); err != nil {
			return Preview{}, err
		}
		visible, err := book.GetSheetVisible(name)
		if err != nil {
			return Preview{}, err
		}
		if !visible {
			continue
		}
		if !s.addSheet(name) {
			break
		}
		rows, err := book.Rows(name)
		if err != nil {
			return Preview{}, err
		}
		for rows.Next() {
			if err = ctx.Err(); err != nil {
				break
			}
			var cells []string
			cells, err = rows.Columns()
			if err != nil || !s.addRow(cells) {
				break
			}
		}
		if err == nil {
			err = rows.Error()
		}
		_ = rows.Close()
		if err != nil {
			return Preview{}, err
		}
	}
	return s.Preview, nil
}

func (s *sheetPreview) readXLS(ctx context.Context, reader *io.SectionReader) (Preview, error) {
	book, err := xls.OpenReader(reader)
	if err != nil {
		return Preview{}, err
	}
	for _, sheet := range book.GetSheets() {
		if !s.addSheet(sheet.GetName()) {
			break
		}
		count := sheet.GetNumberRows()
		for i := 0; i < count; i++ {
			if err := ctx.Err(); err != nil {
				return Preview{}, err
			}
			row, err := sheet.GetRow(i)
			if err != nil {
				return Preview{}, err
			}
			cells := row.GetCols()
			values := make([]string, len(cells))
			for n, cell := range cells {
				values[n] = cell.GetString()
			}
			if !s.addRow(values) {
				break
			}
		}
	}
	return s.Preview, nil
}
