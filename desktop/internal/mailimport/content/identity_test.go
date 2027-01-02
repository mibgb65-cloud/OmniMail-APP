package content

import (
	"strings"
	"testing"

	"omnimail/internal/mailproto"
)

func TestRecoveryMatchesText(t *testing.T) {
	long := strings.Repeat("你好", 40)
	for _, tc := range []struct {
		stored, plain, html string
		match               bool
	}{
		{"", "仅有服务器正文", "", true},
		{"合同 310", "合同 3100", "", false},
		{"收款", "暂不收款", "", false},
		{"金额 10.25", "金额 10.26", "", false},
		{"合同 310", "合同 3100", "<!-- 合同 310 --><p>合同 3100</p>", false},
		{"合同 310", "", "<head><title>发件人</title></head><style>p { color:red }</style><script>alert(1)</script><!-- 隐藏部分 --><p>合同</p><div>310</div>", true},
		{"消息?", "消息🙂", "", false},
		{long + "?", long + "0", "", false},
		{long + "?", long + "🙂", "", true},
		{long + "?", long + "🙂1", "", false},
		{long + strings.Repeat("?", 6), long + strings.Repeat("🙂", 6), "", false},
	} {
		if MatchesText(tc.stored, tc.plain, tc.html) != tc.match {
			t.Errorf("匹配结果不符 %+v", tc)
		}
	}
}

func TestRecoveryCompleteParts(t *testing.T) {
	file := mailproto.ParsedAttachment{Filename: "test.pdf", Data: []byte("content")}
	pic := mailproto.ParsedAttachment{ContentID: "pic", IsInline: true, Data: []byte("picture")}
	for _, tc := range []struct {
		name     string
		parts    []mailproto.ParsedAttachment
		html     string
		expected int
		ok       bool
	}{
		{"只有附件", []mailproto.ParsedAttachment{file}, "", 1, true},
		{"只有图片", []mailproto.ParsedAttachment{pic}, `<img src="cid:pic">`, 1, true},
		{"图片正文", nil, `<img src="data:image/png;base64,iVBORw0KGgo=">`, 0, true},
		{"外链图片", nil, `<img src="https://example.test/photo.png">`, 0, true},
		{"缺少内嵌图片", nil, `<img src="cid:missing"><img src="https://example.test/photo.png">`, 0, false},
		{"已清除的内容", nil, `<img src="javascript:invalid"><script>bad</script>`, 0, false},
		{"只有注释", nil, `<!-- <img src="https://example.test/photo.png"> -->`, 0, false},
		{"只有名称", []mailproto.ParsedAttachment{{Filename: "test.pdf"}}, "", 1, false},
		{"有文件缺图片", []mailproto.ParsedAttachment{file}, `<img src="cid:pic">`, 1, false},
		{"数量不足", []mailproto.ParsedAttachment{file}, "", 2, false},
		{"正文为空", nil, "<p> </p>", 0, false},
	} {
		p := &mailproto.ParsedEmail{BodyHTML: tc.html, Attachments: tc.parts}
		if CompleteParts(p, tc.expected) != tc.ok {
			t.Error(tc.name)
		}
	}
}
