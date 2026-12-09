package mailsignal

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"omnimail/internal/mailproto"
)

const DigestVersion = 1

type Digest struct {
	IsAutomated bool
	ChatPreview string
	RichLayout  bool
}

func ComputeDigest(senderEmail, snippet, rawHeaders, bodyText, bodyHTML string) Digest {
	return Digest{
		IsAutomated: IsAutomatedMailSignal(senderEmail, rawHeaders, bodyText, bodyHTML),
		ChatPreview: ComputeChatPreview(snippet, bodyText, bodyHTML),
		RichLayout:  HasRichLayout(bodyHTML),
	}
}

// ComputeChatPreview 供摘要和冷读共用，避免已有纯文本时仍解析 HTML。
func ComputeChatPreview(snippet, bodyText, bodyHTML string) string {
	quoteHTML := bodyHTML
	if strings.TrimSpace(bodyText) != "" {
		quoteHTML = ""
	}
	paras, _, _ := mailproto.StripQuotedMailBody(bodyText, quoteHTML)
	return CleanChatPreview(snippet, bodyText, bodyHTML, paras)
}

func HasRichLayout(bodyHTML string) bool {
	return reRichLayout.MatchString(bodyHTML)
}

var (
	reBulkHeaders = regexp.MustCompile(`(?im)^(?:list-unsubscribe|list-id|feedback-id|x-campaign|x-mailgun-variables|x-sg-eid)\s*:|^precedence\s*:\s*(?:bulk|list|junk)|^auto-submitted\s*:\s*auto-`)
	reAutoLocal   = regexp.MustCompile(`(?i)(?:^|[-_.+])(noreply|no-reply|donotreply|mailer-daemon|postmaster|bounces?|notifications?|notify|newsletters?|updates?|alerts?|digest|editorpicks|breakingnews|nytdirect|billing|invoices?|receipts?|renewals?|security|verify|verification|marketing|promotions?|promo|offers|deals|automated|system|robot)(?:$|[-_.+])`)
	reAutoSubdom  = regexp.MustCompile(`(?i)@(?:e|em|mail|email|news|newsletter|notifications?|notify|alerts?|updates?|bounces?|marketing|promo|accountprotection)\.[a-z0-9.-]+$`)
	reUnsubFooter = regexp.MustCompile(`(?i)\b(?:unsubscribe|opt\s+out\s+of|manage\s+your\s+email\s+settings|manage\s+preferences|view\s+in\s+browser|trouble\s+viewing\s+this\s+email)\b|取消订阅|退订|管理邮件偏好|在浏览器中查看`)
	reHTMLTagHint = regexp.MustCompile(`(?is)<\s*(?:!doctype|html|head|body|style|table|div|p|br|span|img|a)\b`)
	reAngleURL    = regexp.MustCompile(`<\s*(https?://[^>\s]+)\s*>`)
	reRichLayout  = regexp.MustCompile(`(?is)<\s*(?:img|table|svg|picture|video)\b|background-image\s*:`)
)

var automatedPrefixes = []string{
	"noreply", "no-reply", "no_reply", "donotreply", "do-not-reply",
	"mailer-daemon", "postmaster", "bounce", "bounces", "notification", "notifications",
}

func IsAutomatedAddress(email string) bool {
	low := strings.ToLower(strings.TrimSpace(email))
	at := strings.IndexByte(low, '@')
	if at <= 0 {
		return true
	}
	local := low[:at]
	for _, p := range automatedPrefixes {
		if local == p || strings.HasPrefix(local, p+"+") || strings.HasPrefix(local, p+"-") {
			return true
		}
	}
	return false
}

func IsAutomatedMailSignal(senderEmail, rawHeaders, bodyText, bodyHTML string) bool {
	low := strings.ToLower(strings.TrimSpace(senderEmail))
	if IsAutomatedAddress(low) {
		return true
	}
	if at := strings.IndexByte(low, '@'); at > 0 {
		if reAutoLocal.MatchString(low[:at]) || reAutoSubdom.MatchString(low[at:]) {
			return true
		}
	}
	if rawHeaders != "" && reBulkHeaders.MatchString(rawHeaders) {
		return true
	}
	sample := bodyText
	if len(sample) > 6000 {
		sample = sample[len(sample)-6000:]
	}
	if reUnsubFooter.MatchString(sample) {
		return true
	}
	if bodyHTML != "" {
		tail := bodyHTML
		if len(tail) > 12000 {
			tail = tail[len(tail)-12000:]
		}
		if reUnsubFooter.MatchString(tail) {
			return true
		}
	}
	return false
}

func CleanChatParagraphLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	if reHTMLTagHint.MatchString(trimmed) {
		trimmed = strings.TrimSpace(mailproto.StripHTMLToText(trimmed))
	}
	cleaned := strings.TrimSpace(reAngleURL.ReplaceAllString(trimmed, ""))
	if cleaned != "" {
		trimmed = cleaned
	} else {
		trimmed = reAngleURL.ReplaceAllString(trimmed, "$1")
	}
	return strings.Join(strings.Fields(trimmed), " ")
}

func CleanChatPreview(snippet, bodyText, bodyHTML string, cleanParas []string) string {
	for _, p := range cleanParas {
		if c := CleanChatParagraphLine(p); c != "" && !strings.HasPrefix(strings.ToLower(c), "http") {
			return truncateRunes(c, 110)
		}
	}
	for _, cand := range []string{snippet, bodyText} {
		if c := CleanChatParagraphLine(cand); c != "" {
			return truncateRunes(c, 110)
		}
	}
	return truncateRunes(CleanChatParagraphLine(mailproto.StripHTMLToText(bodyHTML)), 110)
}

func truncateRunes(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit]) + "…"
}
