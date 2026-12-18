package documentread

import (
	"fmt"
	"io"

	"github.com/ledongthuc/pdf"
)

func readPDF(src io.ReaderAt, size int64, sink *textPage) error {
	reader, err := pdf.NewReader(src, size)
	if err != nil {
		return err
	}
	for number := 1; number <= reader.NumPage(); number++ {
		if err := sink.ctx.Err(); err != nil {
			return err
		}
		text, err := reader.Page(number).GetPlainText(nil)
		if err != nil {
			return err
		}
		if text == "" {
			continue
		}
		if err := sink.append(fmt.Sprintf("\n[第 %d 页]\n%s", number, text)); err != nil {
			return err
		}
	}
	return nil
}
