package documentread

import (
	"fmt"
	"io"
	"strings"

	"github.com/shakinm/xlsReader/xls"
	"github.com/xuri/excelize/v2"
)

func readSpreadsheet(src io.ReaderAt, size int64, sink *textPage) error {
	book, err := excelize.OpenReader(io.NewSectionReader(src, 0, size), excelize.Options{UnzipSizeLimit: maxExpandedBytes, UnzipXMLSizeLimit: 8 << 20})
	if err != nil {
		return err
	}
	defer book.Close()
	for _, name := range book.GetSheetList() {
		if err := sink.append("\n[工作表 " + name + "]\n"); err != nil {
			return err
		}
		rows, err := book.Rows(name)
		if err != nil {
			return err
		}
		rowNumber := 0
		for rows.Next() {
			rowNumber++
			cells, readErr := rows.Columns()
			if readErr == nil {
				readErr = appendSheetRow(sink, rowNumber, cells)
			}
			if readErr != nil {
				_ = rows.Close()
				return readErr
			}
		}
		readErr := rows.Error()
		_ = rows.Close()
		if readErr != nil {
			return readErr
		}
	}
	return nil
}

func readLegacySpreadsheet(src io.ReaderAt, size int64, sink *textPage) error {
	book, err := xls.OpenReader(io.NewSectionReader(src, 0, size))
	if err != nil {
		return err
	}
	for _, sheet := range book.GetSheets() {
		if err := sink.append("\n[工作表 " + sheet.GetName() + "]\n"); err != nil {
			return err
		}
		for n, row := range sheet.GetRows() {
			cells := row.GetCols()
			values := make([]string, len(cells))
			for i, cell := range cells {
				values[i] = cell.GetString()
			}
			if err := appendSheetRow(sink, n+1, values); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendSheetRow(sink *textPage, row int, cells []string) error {
	if len(cells) == 0 {
		return nil
	}
	return sink.append(fmt.Sprintf("%d\t%s\n", row, strings.Join(cells, "\t")))
}
