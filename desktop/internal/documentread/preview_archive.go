package documentread

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
)

const maxPreviewExpanded = 96 << 20

type officePreview struct {
	sheetPreview
	ctx                        context.Context
	files                      map[string]*zip.File
	blocks, imageBytes, pixels int
}

func previewArchive(ctx context.Context, src io.ReaderAt, size int64, ext string) (Preview, error) {
	archive, err := zip.NewReader(src, size)
	if err != nil {
		return Preview{}, err
	}
	if len(archive.File) > 6000 {
		return Preview{}, ErrPreviewLimit
	}
	doc := officePreview{ctx: ctx, files: make(map[string]*zip.File)}
	var expanded uint64
	for _, file := range archive.File {
		if file.UncompressedSize64 > maxPreviewExpanded-expanded {
			return Preview{}, ErrPreviewLimit
		}
		expanded += file.UncompressedSize64
		if doc.files[file.Name] != nil {
			return Preview{}, errPreviewInvalid
		}
		doc.files[file.Name] = file
	}
	switch {
	case doc.files["xl/workbook.xml"] != nil:
		return previewWorkbook(ctx, src, size, false)
	case doc.files["word/document.xml"] != nil:
		doc.Kind = "document"
		doc.addSheet("")
		err = doc.readPart("word/document.xml")
	case doc.files["ppt/presentation.xml"] != nil:
		doc.Kind = "slides"
		err = doc.readSlides()
	case doc.files["content.xml"] != nil && (ext == ".odt" || ext == ".ods" || ext == ".odp"):
		doc.Kind = map[string]string{".odt": "document", ".ods": "sheet", ".odp": "slides"}[ext]
		if doc.Kind == "document" {
			doc.addSheet("")
		}
		err = doc.readPart("content.xml")
	case ext == ".zip":
		doc.Kind = "archive"
		doc.addSheet("")
		for _, file := range archive.File {
			if file.FileInfo().IsDir() {
				continue
			}
			if !doc.addRow([]string{file.Name, strconv.FormatUint(file.UncompressedSize64, 10)}) {
				break
			}
		}
	default:
		return Preview{}, ErrUnsupported
	}
	if err == errPageFull {
		doc.Truncated = true
		err = nil
	}
	if len(doc.Pages) == 0 && err == nil {
		return Preview{}, errPreviewInvalid
	}
	return doc.Preview, err
}

func attr(tag xml.StartElement, key string) string {
	for _, a := range tag.Attr {
		if a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}

func (d *officePreview) walk(name string, visit func(xml.Token) error) error {
	file := d.files[name]
	if file == nil {
		return errPreviewInvalid
	}
	r, err := file.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	decoder := xml.NewDecoder(r)
	depth := 0
	for {
		if err := d.ctx.Err(); err != nil {
			return err
		}
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch token.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
		if depth > 128 {
			return ErrPreviewLimit
		}
		if err := visit(token); err != nil {
			return err
		}
	}
}

// 只解析包内关系。目标只作为当前 ZIP 成员的键，不交给文件系统或网络。
func (d *officePreview) relations(part string) (map[string]string, error) {
	name := path.Join(path.Dir(part), "_rels", path.Base(part)+".rels")
	if d.files[name] == nil {
		return nil, nil
	}
	links := map[string]string{}
	err := d.walk(name, func(token xml.Token) error {
		tag, ok := token.(xml.StartElement)
		if !ok || tag.Name.Local != "Relationship" || strings.EqualFold(attr(tag, "TargetMode"), "External") {
			return nil
		}
		target := attr(tag, "Target")
		if strings.ContainsAny(target, ":\\") || strings.HasPrefix(target, "//") {
			return nil
		}
		if !strings.HasPrefix(target, "/") {
			target = path.Join(path.Dir(part), target)
		}
		target = strings.TrimPrefix(path.Clean(target), "/")
		if d.files[target] != nil {
			links[attr(tag, "Id")] = target
		}
		return nil
	})
	return links, err
}

func (d *officePreview) readSlides() error {
	const part = "ppt/presentation.xml"
	links, err := d.relations(part)
	if err != nil {
		return err
	}
	var names []string
	err = d.walk(part, func(token xml.Token) error {
		tag, ok := token.(xml.StartElement)
		if ok && tag.Name.Local == "sldId" {
			for _, a := range tag.Attr {
				if name := links[a.Value]; a.Name.Local == "id" && a.Name.Space != "" && strings.HasPrefix(name, "ppt/slides/") {
					names = append(names, name)
				}
			}
		}
		if len(names) > maxPreviewPages {
			return errPageFull
		}
		return nil
	})
	if err != nil && err != errPageFull {
		return err
	}
	if len(names) == 0 {
		for name := range d.files {
			if strings.HasPrefix(name, "ppt/slides/slide") && strings.HasSuffix(name, ".xml") {
				names = append(names, name)
			}
		}
		slices.SortFunc(names, compareOfficePart)
	}
	for _, name := range names {
		if !d.addSheet("") {
			break
		}
		if err = d.readPart(name); err != nil {
			return err
		}
	}
	return nil
}
