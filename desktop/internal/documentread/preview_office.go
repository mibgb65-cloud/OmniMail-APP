package documentread

import (
	"encoding/xml"
	"strings"
	"unicode/utf8"
)

type partReader struct {
	*officePreview
	links             map[string]string
	odf               bool
	skip, textDepth   int
	paragraph         strings.Builder
	style             string
	table             [][]string
	row               []string
	emptyRows         int
	cell              bool
	repeat, rowRepeat int
}

func (d *officePreview) readPart(name string) error {
	links, err := d.relations(name)
	if err != nil {
		return err
	}
	part := partReader{officePreview: d, links: links, odf: name == "content.xml"}
	return d.walk(name, func(token xml.Token) error {
		switch t := token.(type) {
		case xml.StartElement:
			if part.skip > 0 {
				part.skip++
				return nil
			}
			return part.start(t)
		case xml.EndElement:
			if part.skip > 0 {
				part.skip--
				return nil
			}
			return part.end(t.Name.Local)
		case xml.CharData:
			if part.skip == 0 && part.textDepth > 0 {
				if part.paragraph.Len()+len(t) > maxPreviewChars*4 {
					return errPageFull
				}
				part.paragraph.Write(t)
			}
		}
		return nil
	})
}

func (p *partReader) start(tag xml.StartElement) error {
	switch tag.Name.Local {
	case "del", "instrText", "annotation", "tracked-changes", "Fallback", "script", "scripts":
		p.skip = 1
	case "page":
		if p.odf && p.Kind == "slides" && !p.addSheet(attr(tag, "name")) {
			return errPageFull
		}
	case "p", "h":
		if p.odf {
			p.textDepth++
		}
		p.style = "paragraph"
		if tag.Name.Local == "h" {
			p.style = "heading"
		}
	case "pStyle":
		style := strings.ToLower(attr(tag, "val"))
		if style == "title" || style == "1" || style == "heading1" || style == "标题1" {
			p.style = "heading"
		} else if strings.HasPrefix(style, "heading") || strings.HasPrefix(style, "标题") || style == "2" || style == "3" {
			p.style = "subheading"
		}
	case "numPr", "buChar", "buAutoNum":
		p.style = "list"
	case "t":
		if !p.odf {
			p.textDepth++
		}
	case "tab":
		p.paragraph.WriteByte('\t')
	case "s":
		if p.odf {
			p.paragraph.WriteByte(' ')
		}
	case "br", "line-break":
		p.paragraph.WriteByte('\n')
	case "blip":
		return p.picture(p.links[attr(tag, "embed")])
	case "image":
		if p.odf {
			return p.picture(attr(tag, "href"))
		}
	case "table":
		p.emptyRows = 0
		if p.Kind == "sheet" && !p.addSheet(attr(tag, "name")) {
			return errPageFull
		}
	case "table-row", "tr":
		p.row = nil
		p.rowRepeat = repeatCount(tag, "number-rows-repeated", maxPreviewRows)
	case "table-cell", "covered-table-cell", "tc":
		p.cell = true
		p.repeat = repeatCount(tag, "number-columns-repeated", maxPreviewCols)
	}
	return nil
}

func (p *partReader) end(tag string) error {
	switch tag {
	case "t":
		if !p.odf && p.textDepth > 0 {
			p.textDepth--
		}
	case "p", "h":
		if p.odf && p.textDepth > 0 {
			p.textDepth--
		}
		if p.cell {
			p.paragraph.WriteByte('\n')
			return nil
		}
		body := strings.TrimSpace(p.paragraph.String())
		p.paragraph.Reset()
		if body == "" || p.Kind == "sheet" {
			return nil
		}
		p.chars += utf8.RuneCountInString(body)
		if p.chars > maxPreviewChars {
			return errPageFull
		}
		return p.appendBlock(PreviewBlock{Type: p.style, Text: body})
	case "table-cell", "covered-table-cell", "tc":
		p.cell = false
		value := strings.TrimSpace(p.paragraph.String())
		p.paragraph.Reset()
		if value != "" && len(p.row)+p.repeat > maxPreviewCols {
			p.Truncated = true
		}
		for i := 0; i < p.repeat && len(p.row) < maxPreviewCols; i++ {
			p.row = append(p.row, value)
		}
	case "tr", "table-row":
		return p.flushRow()
	case "tbl", "table":
		if len(p.table) > 0 {
			block := PreviewBlock{Type: "table", Rows: p.table}
			p.table = nil
			return p.appendBlock(block)
		}
	}
	return nil
}

func (p *partReader) appendBlock(block PreviewBlock) error {
	if len(p.Pages) == 0 {
		return errPreviewInvalid
	}
	p.blocks++
	if p.blocks > 6000 {
		return errPageFull
	}
	page := &p.Pages[len(p.Pages)-1]
	page.Blocks = append(page.Blocks, block)
	return nil
}
