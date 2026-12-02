package mailproto

import (
	"html"
	"regexp"
	"strings"
)

var (
	reHTMLQuoteContainer = regexp.MustCompile(`(?is)<(blockquote|div)\b[^>]*(?:class\s*=\s*["'][^"']*(?:gmail_quote|yahoo_quoted|moz-cite-prefix|outlook_quote)[^"']*["']|id\s*=\s*["'](?:divRplyFwdMsg|appendonsend)["'])[^>]*>.*$`)
	reHTMLBlockquote     = regexp.MustCompile(`(?is)<blockquote\b[^>]*>.*?</blockquote>`)
	reHTMLBreakTag       = regexp.MustCompile(`(?i)<\s*(?:br\s*/?|/p|/div|/li|/tr)\s*>`)
	reQuoteIntroEn       = regexp.MustCompile(`(?i)^on\s+.+\bwrote\s*[:：]\s*$`)
	reQuoteIntroZh       = regexp.MustCompile(`^(?:在\s*.+(?:写道|写到)|.+于\s*\d{4}.*写道)\s*[:：]\s*$`)
	reOriginalDivider    = regexp.MustCompile(`(?i)^[-_=\s]{2,}\s*(?:original message|原始邮件|转发的邮件|forwarded message|reply message)\s*[-_=\s]{2,}$`)
	reHeaderBlockFrom    = regexp.MustCompile(`(?i)^(?:from|发件人)\s*[:：]\s*\S+`)
	reHeaderBlockNext    = regexp.MustCompile(`(?i)^(?:sent|date|to|cc|subject|发送时间|日期|收件人|抄送|主题)\s*[:：]`)
	reMobileSignOff      = regexp.MustCompile(`(?i)^(?:发自我的\s*(?:iphone|ipad|华为|小米|荣耀|android)|sent from my (?:iphone|ipad|galaxy|android)|get outlook for (?:ios|android))\b`)
)

// StripQuotedMailBody 剥离邮件回复中的历史引用块与尾部签名，返回适合聊天气泡渲染的段落列表。
// 若剥离后正文为空（如纯转发邮件），则回退保留完整段落，确保气泡不出现空白丢失。
func StripQuotedMailBody(bodyText, bodyHTML string) (paragraphs []string, trimmedLines int, hasTrimmed bool) {
	source := strings.TrimSpace(bodyText)
	htmlTrimmed := false
	if source == "" && strings.TrimSpace(bodyHTML) != "" {
		strippedHTML := reHTMLQuoteContainer.ReplaceAllString(bodyHTML, "")
		strippedHTML = reHTMLBlockquote.ReplaceAllString(strippedHTML, "")
		if len(strippedHTML) < len(bodyHTML) {
			htmlTrimmed = true
		}
		source = htmlToLinePreservingText(strippedHTML)
	}
	fullParas := splitCleanParagraphs(firstNonEmptyText(source, htmlToLinePreservingText(bodyHTML)))
	if len(fullParas) == 0 {
		return nil, 0, false
	}

	rawLines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	var kept []string
	totalNonEmpty := 0
	for _, l := range rawLines {
		if strings.TrimSpace(l) != "" {
			totalNonEmpty++
		}
	}

	for i := 0; i < len(rawLines); i++ {
		trimmed := strings.TrimSpace(rawLines[i])
		if isQuoteBoundary(rawLines, i, trimmed) {
			trimmedLines += countNonEmptyLines(rawLines[i:])
			hasTrimmed = true
			break
		}
		if strings.HasPrefix(trimmed, ">") {
			trimmedLines++
			hasTrimmed = true
			continue
		}
		if isSignatureBoundary(rawLines, i, trimmed) {
			trimmedLines += countNonEmptyLines(rawLines[i:])
			hasTrimmed = true
			break
		}
		kept = append(kept, rawLines[i])
	}

	cleanParas := splitCleanParagraphs(strings.Join(kept, "\n"))
	if len(cleanParas) == 0 {
		return fullParas, 0, false
	}
	if htmlTrimmed && trimmedLines == 0 {
		hasTrimmed = true
		trimmedLines = max(1, totalNonEmpty/3)
	}
	return cleanParas, trimmedLines, hasTrimmed
}

func isQuoteBoundary(lines []string, idx int, trimmed string) bool {
	if trimmed == "" {
		return false
	}
	if reOriginalDivider.MatchString(trimmed) || reQuoteIntroEn.MatchString(trimmed) || reQuoteIntroZh.MatchString(trimmed) {
		return true
	}
	// 处理跨两行的 "On Mon, Nov 30...\n... wrote:"
	if strings.HasPrefix(strings.ToLower(trimmed), "on ") && idx+1 < len(lines) {
		merged := trimmed + " " + strings.TrimSpace(lines[idx+1])
		if reQuoteIntroEn.MatchString(merged) {
			return true
		}
	}
	if reHeaderBlockFrom.MatchString(trimmed) && idx+1 < len(lines) {
		next := strings.TrimSpace(lines[idx+1])
		if reHeaderBlockNext.MatchString(next) {
			return true
		}
	}
	return false
}

func isSignatureBoundary(lines []string, idx int, trimmed string) bool {
	if idx == 0 {
		return false
	}
	raw := strings.TrimRight(lines[idx], "\r")
	if raw == "-- " || trimmed == "--" || reMobileSignOff.MatchString(trimmed) {
		// 仅当位于邮件后半段或剩余非空行不超过 10 行时视为尾部签名
		rem := countNonEmptyLines(lines[idx:])
		return rem <= 10
	}
	return false
}

func htmlToLinePreservingText(rawHTML string) string {
	if strings.TrimSpace(rawHTML) == "" {
		return ""
	}
	clean := reHTMLStyleScript.ReplaceAllString(rawHTML, " ")
	clean = reHTMLBreakTag.ReplaceAllString(clean, "\n")
	clean = reHTMLTags.ReplaceAllString(clean, " ")
	return html.UnescapeString(clean)
}

func splitCleanParagraphs(text string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		t := strings.Join(strings.Fields(strings.TrimSpace(line)), " ")
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func countNonEmptyLines(lines []string) int {
	n := 0
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

func firstNonEmptyText(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
