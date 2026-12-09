package security

import (
	"strings"
	"testing"
)

func TestSanitizeSignatureHTMLPreservesRichTablesAndStyles(t *testing.T) {
	raw := `
		<table cellpadding="0" cellspacing="0" border="0" style="font-family: Arial, sans-serif; color: #333333; position: fixed; z-index: 9999;">
			<tr>
				<td style="padding-right: 12px; border-right: 2px solid #2563eb;">
					<img src="https://example.com/logo.png" width="48" height="48" alt="Logo" onerror="alert(1)" />
				</td>
				<td style="padding-left: 12px;">
					<strong style="color: #0f172a; font-size: 14px;">张三</strong><br/>
					<a href="https://omnimail.app" onclick="evil()">omnimail.app</a>
					<a href="javascript:alert(1)">bad</a>
				</td>
			</tr>
		</table>
		<script>alert('xss')</script>
		<style>body{display:none}</style>
	`

	clean := SanitizeSignatureHTML(raw)
	if strings.Contains(clean, "<script") || strings.Contains(clean, "<style") {
		t.Fatalf("expected script/style removed, got: %s", clean)
	}
	if strings.Contains(clean, "onerror") || strings.Contains(clean, "onclick") || strings.Contains(clean, "javascript:") {
		t.Fatalf("expected event handlers and javascript href removed, got: %s", clean)
	}
	if strings.Contains(clean, "position: fixed") || strings.Contains(clean, "z-index") {
		t.Fatalf("expected unsafe CSS properties stripped, got: %s", clean)
	}
	if !strings.Contains(clean, "<table") || !strings.Contains(clean, "<td") {
		t.Fatalf("expected table layout preserved, got: %s", clean)
	}
	if !strings.Contains(clean, `src="https://example.com/logo.png"`) {
		t.Fatalf("expected https logo img preserved, got: %s", clean)
	}
	if !strings.Contains(clean, `color: #0f172a`) || !strings.Contains(clean, `border-right: 2px solid #2563eb`) {
		t.Fatalf("expected safe inline styles preserved, got: %s", clean)
	}
	if !strings.Contains(clean, `href="https://omnimail.app"`) {
		t.Fatalf("expected safe link preserved, got: %s", clean)
	}
}

func TestSanitizeSignatureHTMLStripsDangerousImageAndStyleURL(t *testing.T) {
	raw := `<div style="background: url(https://evil.example/x.png); color: #222;"><img src="javascript:alert(1)" /><img src="data:image/svg+xml;base64,PHN2Zz4=" />安全文本</div>`
	clean := SanitizeSignatureHTML(raw)
	if strings.Contains(clean, "evil.example") || strings.Contains(clean, "javascript:") || strings.Contains(clean, "svg+xml") {
		t.Fatalf("expected dangerous urls stripped, got: %s", clean)
	}
	if !strings.Contains(clean, "color: #222") || !strings.Contains(clean, "安全文本") {
		t.Fatalf("expected safe content preserved, got: %s", clean)
	}
}

func TestSignatureHTMLToPlainText(t *testing.T) {
	raw := `<p><strong>张三</strong><br/>产品经理 &amp; 架构师</p><p><a href="https://omnimail.app">OmniMail</a></p>`
	plain := SignatureHTMLToPlainText(raw)
	want := "张三\n产品经理 & 架构师\nOmniMail"
	if plain != want {
		t.Fatalf("unexpected plain text:\nwant: %q\ngot:  %q", want, plain)
	}
}
