package mailproto

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestInlineImagesFitAcrossMIME(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1280, 720))); err != nil {
		t.Fatal(err)
	}
	src := `<p>图纸</p><img src="/omnimail-cid/first" style="max-width: 100%; height: auto"><img src="/omnimail-cid/second" width="50%" style="width: 50%; max-width: 100%; height: auto"><blockquote><img src="/omnimail-cid/first"></blockquote>`
	src = `<div data-omnimail-signature="1"><div>--</div><img src="/omnimail-cid/first"></div>` + src
	built, err := BuildRFC5322(BuildMessageInput{FromEmail: "author@example.test", To: []string{"recipient@example.test"}, Subject: "Test", BodyText: "图纸", BodyHTML: src, InlineImages: []InlineImage{
		{AttachmentID: "first", ContentID: "one@example.test", Filename: "first.png", MimeType: "image/png", Data: buf.Bytes()},
		{AttachmentID: "second", ContentID: "two@example.test", Filename: "second.png", MimeType: "image/png", Data: buf.Bytes()},
	}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseRawMessage(built.RawBytes)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(p.BodyHTML, `width="640"`) != 1 || !strings.Contains(p.BodyHTML, `width="50%"`) || strings.Count(p.BodyHTML, "max-width: 100%") != 2 || !strings.Contains(p.BodyHTML, `<blockquote><img src="cid:one@example.test"></blockquote>`) {
		t.Error(p.BodyHTML)
	}
	if !strings.Contains(p.BodyHTML, `<div data-omnimail-signature="1"><div>--</div><img src="cid:one@example.test"></div>`) {
		t.Error("签名中的图片被修改")
	}
	if len(p.Attachments) != 2 || !bytes.Equal(p.Attachments[0].Data, buf.Bytes()) || !bytes.Equal(p.Attachments[1].Data, buf.Bytes()) {
		t.Fatal("原图发生变化")
	}
}
