package mailproto

import (
	"strings"
	"testing"
)

func TestBuildRFC5322PreservesRichFormattingStyles(t *testing.T) {
	richHTML := `<h2 style="text-align: center">季度总结</h2><p style="text-align: right"><span style="color: #dc2626; background-color: #fef08a; font-size: 18px">重点数据</span></p><p><img src="/omnimail-cid/dimg-3003" data-cid="img-3@omnimail.local" width="50%" style="width: 50%" /></p>`
	built, err := BuildRFC5322(BuildMessageInput{
		FromEmail: "alice@example.com",
		To:        []string{"bob@example.com"},
		Subject:   "富文本样式保留测试",
		BodyText:  "季度总结\n重点数据",
		BodyHTML:  richHTML,
		InlineImages: []InlineImage{
			{
				AttachmentID: "dimg-3003",
				ContentID:    "img-3@omnimail.local",
				Filename:     "chart.png",
				MimeType:     "image/png",
				Data:         tinyPNGBytes,
			},
		},
	})
	if err != nil {
		t.Fatalf("BuildRFC5322 rich styles failed: %v", err)
	}
	parsed, err := ParseRawMessage(built.RawBytes)
	if err != nil {
		t.Fatalf("ParseRawMessage failed: %v", err)
	}
	for _, want := range []string{
		`text-align: center`,
		`text-align: right`,
		`color: #dc2626`,
		`background-color: #fef08a`,
		`font-size: 18px`,
		`src="cid:img-3@omnimail.local"`,
		`width="50%"`,
	} {
		if !strings.Contains(parsed.BodyHTML, want) {
			t.Fatalf("富文本样式在 MIME 往返后丢失 %q，实际 HTML: %q", want, parsed.BodyHTML)
		}
	}
}
