package mailproto

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestParseRawMessagePreservesTextAndHTMLBodyWithContentID(t *testing.T) {
	plainB64 := base64.StdEncoding.EncodeToString([]byte("Alibaba Cloud AI Website Builder is live!"))
	htmlB64 := base64.StdEncoding.EncodeToString([]byte(`<html><body><h1>78% OFF</h1><p>Launch today</p></body></html>`))
	raw := strings.Join([]string{
		"From: Alibaba Cloud <newsletter@info.alibabacloud.com>",
		"To: user@example.test",
		"Subject: Alibaba Cloud AI Website Builder",
		"MIME-Version: 1.0",
		`Content-Type: multipart/alternative; boundary="=-testBoundary=="`,
		"",
		"--=-testBoundary==",
		"Content-Type: text/plain; charset=utf-8",
		"Content-ID: <6e2d49ba-8cf8-430b-9c09-dedf3c8e759f>",
		"Content-Transfer-Encoding: base64",
		"",
		plainB64,
		"--=-testBoundary==",
		"Content-Type: text/html; charset=utf-8",
		"Content-ID: <a92673ff-6858-47e6-ab42-68c658db830c>",
		"Content-Transfer-Encoding: base64",
		"",
		htmlB64,
		"--=-testBoundary--",
		"",
	}, "\r\n")

	parsed, err := ParseRawMessage([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parsed.BodyText, "AI Website Builder is live") {
		t.Fatalf("带 Content-ID 的 text/plain 正文不应丢失: %q", parsed.BodyText)
	}
	if !strings.Contains(parsed.BodyHTML, "78% OFF") {
		t.Fatalf("带 Content-ID 的 text/html 正文不应丢失: %q", parsed.BodyHTML)
	}
	if len(parsed.Attachments) != 0 {
		t.Fatalf("带 Content-ID 的主正文分段不应被误归类为内联附件: %+v", parsed.Attachments)
	}
	if extracted := ExtractRawBodyHTML([]byte(raw)); !strings.Contains(extracted, "78% OFF") {
		t.Fatalf("ExtractRawBodyHTML 同样应提取带 Content-ID 的 HTML 正文: %q", extracted)
	}
}

func TestParseRawMessageKeepsNamedInlineTextAttachmentSeparate(t *testing.T) {
	raw := strings.Join([]string{
		"From: sender@example.test",
		"To: user@example.test",
		"Subject: Inline named text",
		"MIME-Version: 1.0",
		`Content-Type: multipart/mixed; boundary="mix-1"`,
		"",
		"--mix-1",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"Main body text",
		"--mix-1",
		`Content-Type: text/plain; charset=utf-8; name="note.txt"`,
		"Content-ID: <inline-note-1>",
		`Content-Disposition: inline; filename="note.txt"`,
		"",
		"Attachment note body",
		"--mix-1--",
		"",
	}, "\r\n")

	parsed, err := ParseRawMessage([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(parsed.BodyText) != "Main body text" {
		t.Fatalf("具名内联文本附件不应拼入主正文: %q", parsed.BodyText)
	}
	if len(parsed.Attachments) != 1 || parsed.Attachments[0].Filename != "note.txt" {
		t.Fatalf("具名内联文本附件应保留在附件列表: %+v", parsed.Attachments)
	}
}
