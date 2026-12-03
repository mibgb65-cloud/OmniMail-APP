package mailsignal

import (
	"strings"
	"testing"
)

func TestComputeDigest(t *testing.T) {
	tests := []struct {
		name, sender, headers, text, html string
		want                              Digest
	}{
		{"direct", "alice@example.test", "", "新消息\n\n> 引用不应进入预览", "<p>新消息</p>", Digest{ChatPreview: "新消息"}},
		{"prefix", " No_Reply+tag@example.test ", "", "到账", "", Digest{IsAutomated: true, ChatPreview: "到账"}},
		{"header", "alice@example.test", "List-ID: example.test", "周刊", "<table><tr><td>周刊</td></tr></table>", Digest{IsAutomated: true, ChatPreview: "周刊", RichLayout: true}},
		{"footer", "alice@example.test", "", "活动\n\n取消订阅", "", Digest{IsAutomated: true, ChatPreview: "活动"}},
		{"unicode", "alice@example.test", "", strings.Repeat("邮", 111), "", Digest{ChatPreview: strings.Repeat("邮", 110) + "…"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeDigest(tc.sender, "", tc.headers, tc.text, tc.html); got != tc.want {
				t.Fatalf("摘要 = %+v，期望 %+v", got, tc.want)
			}
		})
	}
}

func TestCleanChatPreviewFallback(t *testing.T) {
	if got := CleanChatPreview(" <div>摘要</div> <https://example.test> ", "", "", []string{"https://example.test"}); got != "摘要" {
		t.Fatalf("预览 = %q，期望摘要", got)
	}
}
