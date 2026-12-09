package mailproto

import "testing"

func TestStripQuotedMailBody_ChineseAndEnglishReplies(t *testing.T) {
	raw := "收到，红线版合同我先下载核对。\n1. 4h SLA 保持不变。\n\n--\n张工 · 架构组\n\n在 2026-11-30 14:15，方明辉 <minghui.fang@startupxyz.com> 写道：\n> 你好，法务刚审完新版协议\n> 请本周五前答复"
	paras, trimmed, ok := StripQuotedMailBody(raw, "")
	if !ok || trimmed < 4 {
		t.Fatalf("expected quote/signature stripped, got ok=%v trimmed=%d", ok, trimmed)
	}
	if len(paras) != 2 || paras[0] != "收到，红线版合同我先下载核对。" {
		t.Fatalf("unexpected clean paragraphs: %#v", paras)
	}

	enRaw := "LGTM, let's ship it today.\n\nSent from my iPhone\n\nOn Mon, Nov 30, 2026 at 2:15 PM\nAlex Chen <alex@example.com> wrote:\n> Ready for review"
	enParas, enTrimmed, enOk := StripQuotedMailBody(enRaw, "")
	if !enOk || enTrimmed < 3 || len(enParas) != 1 || enParas[0] != "LGTM, let's ship it today." {
		t.Fatalf("unexpected english strip: ok=%v trimmed=%d paras=%#v", enOk, enTrimmed, enParas)
	}
}

func TestStripQuotedMailBody_HTMLFallbackAndPureQuoteSafety(t *testing.T) {
	htmlBody := `<div>这些有进展吗？法务早上又问了。</div><div class="gmail_quote"><blockquote>历史长引用内容</blockquote></div>`
	paras, _, ok := StripQuotedMailBody("", htmlBody)
	if !ok || len(paras) != 1 || paras[0] != "这些有进展吗？法务早上又问了。" {
		t.Fatalf("expected html quote stripped, got ok=%v paras=%#v", ok, paras)
	}

	// 纯引用/纯转发邮件不得剥成空白，应安全回退完整正文
	pure := "---- 原始邮件 ----\n发件人: noreply@airline.com\n主题: 行程单确认\n您的航班将于 14:00 起飞"
	fallback, trimmed, hasTrimmed := StripQuotedMailBody(pure, "")
	if hasTrimmed || trimmed != 0 || len(fallback) == 0 {
		t.Fatalf("pure forwarded mail should fallback to non-empty body, got %#v", fallback)
	}
}
