package ai

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	reNewsletterHeaders  = regexp.MustCompile(`(?im)^(?:list-(?:unsubscribe|id|post|archive|help|owner)\s*:|precedence\s*:\s*(?:bulk|list)\b)`)
	reOTPLabel           = regexp.MustCompile(`(?i)(验证码|动态口令|一次性密码|\b(?:verification|security|sign[- ]in|login)\s+code\b|\bone[- ]time\s+(?:passcode|password|code)\b|\botp\b)`)
	rePasswordReset      = regexp.MustCompile(`(?i)(重置密码|密码重置|\breset\s+(?:your\s+)?password\b|\bpassword\s+reset\b)`)
	reResetActionContext = regexp.MustCompile(`(?i)(https?://|\bclick\s+here\b|点击|有效期|\bexpires?\s+in\b|\bignore\s+this\s+email\b)`)
	reOTPCandidate       = regexp.MustCompile(`[A-Za-z]-\d{4,8}|\d{3}[ \t]\d{3}|\d{4}[ \t]\d{4}|\d{4,8}|[A-Z0-9]{4,8}`)
	reRFCPrefix          = regexp.MustCompile(`(?i)\brfc[- \t]*$`)
)

var nonOTPTechPrefixes = []string{
	"SHA", "UTF", "ISO", "RFC", "WIN", "ARM", "AMD", "INT", "UINT", "CRC", "BASE", "HTTP", "IMAP", "SMTP", "OAUTH", "HTML",
}

type byteSpan struct{ start, end int }

func hasNewsletterHeaders(rawHeaders string) bool {
	return rawHeaders != "" && reNewsletterHeaders.MatchString(rawHeaders)
}

func hasStandaloneOTPCode(s string) bool {
	return len(findOTPCodeSpansInRange(s, 0, len(s))) > 0
}

func hasOTPCodeNearLabel(s string, windowRunes int) bool {
	return len(findOTPRedactionSpans(s, windowRunes)) > 0
}

// RedactOTPValues 将 reOTPLabel 前后 ±160 字符窗口内的独立 4–8 位验证码替换为 [REDACTED_CODE]。
func RedactOTPValues(s string) string {
	spans := findOTPRedactionSpans(s, 160)
	if len(spans) == 0 {
		return s
	}
	return replaceRelativeSpans(s, 0, len(s), spans, "[REDACTED_CODE]")
}

func redactOTPInSegments(segments []string) []string {
	joined := strings.Join(segments, "\n")
	spans := findOTPRedactionSpans(joined, 160)
	out := make([]string, len(segments))
	offset := 0
	for i, seg := range segments {
		end := offset + len(seg)
		out[i] = replaceRelativeSpans(seg, offset, end, spans, "[REDACTED_CODE]")
		offset = end + 1
	}
	return out
}

func replaceRelativeSpans(seg string, segStart, segEnd int, spans []byteSpan, replacement string) string {
	var b strings.Builder
	cursor := 0
	replaced := false
	for _, sp := range spans {
		if sp.end <= segStart || sp.start >= segEnd {
			continue
		}
		relStart := max(0, sp.start-segStart)
		relEnd := min(len(seg), sp.end-segStart)
		if relStart < cursor || relStart >= relEnd {
			continue
		}
		b.WriteString(seg[cursor:relStart])
		b.WriteString(replacement)
		cursor = relEnd
		replaced = true
	}
	if !replaced {
		return seg
	}
	b.WriteString(seg[cursor:])
	return b.String()
}

func findOTPRedactionSpans(s string, windowRunes int) []byteSpan {
	labelMatches := reOTPLabel.FindAllStringIndex(s, -1)
	if len(labelMatches) == 0 {
		return nil
	}
	runeOffsets := make([]int, 0, utf8.RuneCountInString(s)+1)
	for idx := range s {
		runeOffsets = append(runeOffsets, idx)
	}
	runeOffsets = append(runeOffsets, len(s))
	totalRunes := len(runeOffsets) - 1

	var raw []byteSpan
	for _, m := range labelMatches {
		rStart := sort.SearchInts(runeOffsets, m[0])
		rEnd := sort.SearchInts(runeOffsets, m[1])
		wStart := runeOffsets[max(0, rStart-windowRunes)]
		wEnd := runeOffsets[min(totalRunes, rEnd+windowRunes)]
		raw = append(raw, findOTPCodeSpansInRange(s, wStart, wEnd)...)
	}
	if len(raw) == 0 {
		return nil
	}
	sort.Slice(raw, func(i, j int) bool {
		if raw[i].start != raw[j].start {
			return raw[i].start < raw[j].start
		}
		return raw[i].end > raw[j].end
	})
	merged := raw[:0]
	for _, sp := range raw {
		if len(merged) == 0 || sp.start > merged[len(merged)-1].end {
			merged = append(merged, sp)
		} else if sp.end > merged[len(merged)-1].end {
			merged[len(merged)-1].end = sp.end
		}
	}
	return merged
}

func findOTPCodeSpansInRange(s string, wStart, wEnd int) []byteSpan {
	sub := s[wStart:wEnd]
	matches := reOTPCandidate.FindAllStringIndex(sub, -1)
	var out []byteSpan
	for _, m := range matches {
		absStart, absEnd := wStart+m[0], wStart+m[1]
		if isStandaloneOTPToken(s, absStart, absEnd) {
			out = append(out, byteSpan{start: absStart, end: absEnd})
		}
	}
	return out
}

func isStandaloneOTPToken(s string, start, end int) bool {
	if start > 0 {
		prev, _ := utf8.DecodeLastRuneInString(s[:start])
		if isASCIIAlphaNum(prev) || prev == '#' {
			return false
		}
		if (prev == '-' || prev == '/' || prev == '.') && start >= 2 && isASCIIAlphaNum(rune(s[start-2])) {
			return false
		}
		if reRFCPrefix.MatchString(s[max(0, start-6):start]) {
			return false
		}
	}
	if end < len(s) {
		next, _ := utf8.DecodeRuneInString(s[end:])
		if isASCIIAlphaNum(next) || next == '%' {
			return false
		}
		if (next == '-' || next == '/' || next == '.') && end+1 < len(s) && isASCIIAlphaNum(rune(s[end+1])) {
			return false
		}
	}
	return isValidOTPLexeme(s[start:end])
}

func isValidOTPLexeme(tok string) bool {
	if len(tok) >= 6 && tok[1] == '-' {
		return true
	}
	if strings.ContainsAny(tok, " \t") {
		return true
	}
	digits, uppers := 0, 0
	for i := 0; i < len(tok); i++ {
		switch c := tok[i]; {
		case c >= '0' && c <= '9':
			digits++
		case c >= 'A' && c <= 'Z':
			uppers++
		default:
			return false
		}
	}
	if uppers == 0 {
		return !(len(tok) == 4 && (strings.HasPrefix(tok, "19") || strings.HasPrefix(tok, "20")))
	}
	if digits < 2 {
		return false
	}
	for _, p := range nonOTPTechPrefixes {
		if strings.HasPrefix(tok, p) {
			return false
		}
	}
	return true
}

func isASCIIAlphaNum(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}
