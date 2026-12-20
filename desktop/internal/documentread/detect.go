package documentread

import (
	"archive/zip"
	"bytes"
	"io"
	"path/filepath"
	"strings"
)

func detectedExtension(name string, source io.ReaderAt, size int64) string {
	ext := strings.ToLower(filepath.Ext(name))
	head := make([]byte, min(size, 512))
	_, _ = source.ReadAt(head, 0)
	trimmed := bytes.TrimSpace(head)
	switch {
	case bytes.HasPrefix(trimmed, []byte("%PDF-")):
		return ".pdf"
	case bytes.HasPrefix(trimmed, []byte(`{\rtf`)):
		return ".rtf"
	case bytes.HasPrefix(trimmed, []byte("PK\x03\x04")):
		archive, err := zip.NewReader(source, size)
		if err != nil {
			return ext
		}
		for _, file := range archive.File {
			switch file.Name {
			case "word/document.xml":
				return ".docx"
			case "xl/workbook.xml":
				return ".xlsx"
			case "ppt/presentation.xml":
				return ".pptx"
			}
		}
	}
	if (ext == ".xls" || ext == ".doc") && bytes.HasPrefix(bytes.ToLower(trimmed), []byte("<html")) {
		return ".html"
	}
	if Supported(name) {
		return ext
	}
	if len(head) > 0 && !bytes.ContainsRune(head, 0) && validUTF8Prefix(head) {
		for _, value := range head {
			if value < 32 && value != '\t' && value != '\r' && value != '\n' {
				return ext
			}
		}
		return ".txt"
	}
	return ext
}
