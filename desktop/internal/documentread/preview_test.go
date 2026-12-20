package documentread

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func zipped(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for name, xml := range parts {
		part, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write([]byte(xml)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func readSample(t *testing.T, name string, data []byte) Preview {
	t.Helper()
	out, err := ReadPreview(t.Context(), name, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPreviewWordStructureAndLocalPictures(t *testing.T) {
	png, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	data := zipped(t, map[string]string{
		"word/document.xml": `<w:document><w:body><w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>报</w:t><w:t>价</w:t></w:r></w:p>
  <w:p><w:del><w:t>旧版</w:t></w:del><w:t>中文</w:t><w:br/><w:t>样品</w:t></w:p>
  <w:tbl><w:tr><w:tc><w:p><w:t>货号</w:t></w:p></w:tc><w:tc><w:p><w:t>112</w:t></w:p></w:tc></w:tr></w:tbl>
  <a:blip r:embed="photo"/><a:blip r:embed="remote"/></w:body></w:document>`,
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="photo" Target="media/photo.png"/><Relationship Id="remote" TargetMode="External" Target="media/photo.png"/></Relationships>`,
		"word/media/photo.png":         string(png),
	})
	out := readSample(t, "attachment.bin", data)
	blocks := out.Pages[0].Blocks
	if len(blocks) != 4 || blocks[0].Type != "heading" || blocks[0].Text != "报价" || blocks[1].Text != "中文\n样品" || blocks[2].Rows[0][1] != "112" || !strings.HasPrefix(blocks[3].Image, "data:image/png;base64,") {
		t.Fatal("文档结构或内嵌图片不匹配")
	}
}

func TestPreviewPresentationFollowsRelationships(t *testing.T) {
	data := zipped(t, map[string]string{
		"ppt/presentation.xml":            `<p:presentation><p:sldIdLst><p:sldId id="1" r:id="last"/><p:sldId id="2" r:id="first"/></p:sldIdLst></p:presentation>`,
		"ppt/_rels/presentation.xml.rels": `<Relationships><Relationship Id="first" Target="slides/slide1.xml"/><Relationship Id="last" Target="slides/slide10.xml"/></Relationships>`,
		"ppt/slides/slide1.xml":           "<a:p><a:t>A</a:t></a:p>", "ppt/slides/slide10.xml": "<a:p><a:t>B</a:t></a:p>",
	})
	out := readSample(t, "slides.PPTX", data)
	if out.Kind != "slides" || len(out.Pages) != 2 || out.Pages[0].Blocks[0].Text != "B" || out.Pages[1].Blocks[0].Text != "A" {
		t.Fatal("幻灯片放映顺序错误")
	}
}

func TestPreviewWorkbookAndDelimitedRows(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if _, err := book.NewSheet("明细"); err != nil {
		t.Fatal(err)
	}
	if err := book.SetCellStr("明细", "C2", "编号\n03"); err != nil {
		t.Fatal(err)
	}
	buf, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	out := readSample(t, "table.xlsx", buf.Bytes())
	if len(out.Pages) != 2 || out.Pages[1].Name != "明细" || out.Pages[1].Rows[1][2] != "编号\n03" {
		t.Fatal("工作表坐标错误")
	}
	encoded, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("产品,数量\r\n\"桌,椅\n套装\",12\r\n"))
	csv := readSample(t, "list.CSV", encoded)
	if csv.Pages[0].Rows[1][0] != "桌,椅\n套装" {
		t.Fatal("CSV 跨行内容错误")
	}
	ods := readSample(t, "pack.ods", zipped(t, map[string]string{"content.xml": `<table:table table:name="库存"><table:table-row><table:table-cell table:number-columns-repeated="2"/><table:table-cell><text:p>可用</text:p></table:table-cell></table:table-row></table:table>`}))
	if ods.Pages[0].Rows[0][2] != "可用" {
		t.Fatal("ODS 重复空列错位")
	}
}

func TestPreviewLimitsAndFallback(t *testing.T) {
	out := readSample(t, "data.tsv", []byte(strings.Repeat("数据\t1\n", maxPreviewRows+1)))
	if !out.Truncated || len(out.Pages[0].Rows) != maxPreviewRows {
		t.Fatal("行数上限错误")
	}
	html := readSample(t, "index.htm", []byte("<p>展示</p><script>隐藏</script>"))
	if strings.TrimSpace(html.Pages[0].Text) != "展示" {
		t.Fatal("HTML 应仅返回可见文本")
	}
	if _, err := ReadPreview(t.Context(), "a.pdf", strings.NewReader("HTML"), 4); err == nil {
		t.Fatal("不能把非 PDF 当作 PDF 返回")
	}
	if _, err := ReadPreview(t.Context(), "a.txt", nil, MaxPreviewBytes+1); !errors.Is(err, ErrPreviewLimit) {
		t.Fatal("缺少文件体积校验")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := ReadPreview(ctx, "a.txt", nil, 3); !errors.Is(err, context.Canceled) {
		t.Fatal("没有响应取消")
	}
}
