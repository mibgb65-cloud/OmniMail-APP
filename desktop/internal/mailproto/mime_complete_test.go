package mailproto

import (
	"strings"
	"testing"
)

func TestParseCompleteMessage(t *testing.T) {
	const raw = `From: sender@example.test
Message-ID: <one@example.test>
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary=mail

--mail
Content-Type: text/plain; charset=utf-8

Hello
--mail
Content-Type: application/octet-stream
Content-Disposition: attachment; filename=test.bin
Content-Transfer-Encoding: base64

QUJDRA==
--mail--
`
	original := strings.ReplaceAll(raw, "\n", "\r\n")
	complete, err := ParseCompleteMessage([]byte(original))
	if err != nil || complete == nil || len(complete.Attachments) != 1 || string(complete.Attachments[0].Data) != "ABCD" {
		t.Fatal("完整原件无法读回", err)
	}
	for _, tc := range []struct{ name, from, to string }{
		{"附件编码损坏", "QUJDRA==", "QUJD!!!="},
		{"附件编码未知", "base64", "invalid-transfer"},
		{"缺少结束分隔符", "--mail--\r\n", ""},
		{"无效字符集", "utf-8", "bad-charset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(strings.Replace(original, tc.from, tc.to, 1))
			if p, err := ParseCompleteMessage(data); err == nil || p != nil {
				t.Error("损坏的原件被当成完整邮件")
			}
			if p, err := ParseRawMessage(data); err != nil || p == nil {
				t.Error("普通读取应保留能够解析的内容", err)
			}
		})
	}
}

func TestCompleteMessageInlineFileWithoutBody(t *testing.T) {
	for _, tc := range []struct{ mime, name, cid string }{
		{"application/pdf", "report.pdf", ""},
		{"image/png", "image.png", "Content-ID: <photo>\r\n"},
		{"message/rfc822", "original.eml", ""},
	} {
		raw := "From: sender@example.test\r\nMessage-ID: <part@example.test>\r\nContent-Disposition: inline; filename=" + tc.name + "\r\nContent-Type: " + tc.mime + "\r\n" + tc.cid + "\r\nOriginal file"
		for _, parse := range []func([]byte) (*ParsedEmail, error){ParseCompleteMessage, ParseRawMessage} {
			p, err := parse([]byte(raw))
			if err != nil || len(p.Attachments) != 1 || p.Attachments[0].Filename != tc.name || p.Attachments[0].IsInline || string(p.Attachments[0].Data) != "Original file" {
				t.Fatal(tc.name, err)
			}
		}
	}
}
