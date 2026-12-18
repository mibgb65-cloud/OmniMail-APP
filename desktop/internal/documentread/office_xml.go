package documentread

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

const maxExpandedBytes = 256 << 20

func readOfficeXML(src io.ReaderAt, size int64, ext string, sink *textPage) error {
	archive, err := zip.NewReader(src, size)
	if err != nil {
		return err
	}
	var selected []*zip.File
	var expanded uint64
	for _, file := range archive.File {
		expanded += file.UncompressedSize64
		if expanded > maxExpandedBytes {
			return errors.New("文档解压体积过大，请使用原文件读取工具")
		}
		name := file.Name
		word := strings.HasPrefix(ext, ".doc") && (name == "word/document.xml" || strings.HasPrefix(name, "word/header") || strings.HasPrefix(name, "word/footer") || name == "word/footnotes.xml" || name == "word/endnotes.xml" || name == "word/comments.xml")
		slides := strings.HasPrefix(ext, ".ppt") && strings.HasPrefix(name, "ppt/slides/slide") && strings.HasSuffix(name, ".xml")
		odf := strings.HasPrefix(ext, ".od") && name == "content.xml"
		if word || slides || odf {
			selected = append(selected, file)
		}
	}
	slices.SortFunc(selected, func(a, b *zip.File) int { return compareOfficePart(a.Name, b.Name) })
	if len(selected) == 0 {
		return errors.New("找不到文档正文")
	}
	for _, file := range selected {
		r, err := file.Open()
		if err != nil {
			return err
		}
		if err = sink.append("\n[" + file.Name + "]\n"); err == nil {
			err = readXMLText(io.LimitReader(r, maxExpandedBytes+1), sink)
		}
		_ = r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func compareOfficePart(a, b string) int {
	if a == "word/document.xml" {
		return -1
	}
	if b == "word/document.xml" {
		return 1
	}
	n := func(s string) int {
		part := strings.TrimSuffix(strings.TrimPrefix(s, "ppt/slides/slide"), ".xml")
		v, _ := strconv.Atoi(part)
		return v
	}
	if strings.HasPrefix(a, "ppt/slides/") {
		return n(a) - n(b)
	}
	return strings.Compare(a, b)
}

func readXMLText(src io.Reader, sink *textPage) error {
	decoder := xml.NewDecoder(src)
	textDepth, skipDepth := 0, 0
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			tag := t.Name.Local
			if tag == "del" || tag == "instrText" {
				skipDepth++
			}
			if tag == "t" || tag == "p" || tag == "h" {
				textDepth++
			}
			if skipDepth == 0 && (tag == "tab" || tag == "s") {
				if err := sink.append("\t"); err != nil {
					return err
				}
			}
			if skipDepth == 0 && (tag == "br" || tag == "line-break") {
				if err := sink.append("\n"); err != nil {
					return err
				}
			}
		case xml.EndElement:
			tag := t.Name.Local
			if (tag == "t" || tag == "p" || tag == "h") && textDepth > 0 {
				textDepth--
			}
			if skipDepth == 0 && (tag == "p" || tag == "h" || tag == "tr" || tag == "table-row") {
				if err := sink.append("\n"); err != nil {
					return err
				}
			}
			if skipDepth == 0 && (tag == "tc" || tag == "table-cell") {
				if err := sink.append("\t"); err != nil {
					return err
				}
			}
			if (tag == "del" || tag == "instrText") && skipDepth > 0 {
				skipDepth--
			}
		case xml.CharData:
			if textDepth > 0 && skipDepth == 0 {
				if err := sink.append(string(t)); err != nil {
					return err
				}
			}
		}
	}
}
