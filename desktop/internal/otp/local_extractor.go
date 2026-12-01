package otp

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	otpCandidate     = regexp.MustCompile(`(?i)[0-9]{3} [0-9]{3}|[a-z]{1,2}-[0-9]{4,8}|[a-z0-9]{4,8}`)
	validCode        = regexp.MustCompile(`(?i)^(?:[a-z]{1,2}-[0-9]{4,8}|[a-z0-9]{4,8})$`)
	technicalCode    = regexp.MustCompile(`(?i)^(?:SHA|UTF|ISO|RFC|HTTP)[0-9]+$`)
	secondsOrAmounts = regexp.MustCompile(`(?i)^\s*(?:[.,][0-9]|[€$¥￥%]|元|(?:USD|CNY|EUR|minutes?|mins?|seconds?|分(?:钟|鐘)?|초|분)\b)`)
	decoyPrefix      = regexp.MustCompile(`(?i)(?:(?:order|invoice|tracking|receipt|ticket|port|version|status|reference|customer|account|total|amount|price)(?:\s*(?:number|no\.?|id))?|订单(?:号)?|单号|編號|金额|(?:SHA|UTF|ISO|RFC|HTTP|INV)[- ]?)[ :：#-]*$`)
	decoyGap         = regexp.MustCompile(`(?i)\b(?:order|invoice|tracking|receipt|ticket|port|version|status|reference|customer|account|amount|price|support|phone|call)\b|订单|单号|金额|[€$¥￥]|\[link\]`)
	otpDuration      = regexp.MustCompile(`(?i)(?:valid|expires?|有效|失效|有効|유효)[^0-9.!。]{0,24}([0-9]{1,4})\s*(?:minutes?\b|mins?\b|分钟|分鐘|分|분)|([0-9]{1,4})\s*(?:分钟|分鐘|分|분)\s*(?:内有效|內有效|后失效|間有効|동안 유효)`)
	explicitMinutes  = regexp.MustCompile(`(?i)\b(?:within|you have) ([0-9]{1,4})\s*(?:minutes?|mins?)\b[^.!?]{0,28}\b(?:enter|use|submit|code|passcode)\b`)
	notVerification  = regexp.MustCompile(`(?i)^\s*(?:(?:is|for)\s+(?:(?:your|the)\s+)?)?(?:order|invoice|tracking|receipt|reference|customer|account|amount|price)\b`)
)

func normalizeCode(v string) string {
	v = strings.ReplaceAll(strings.TrimSpace(v), " ", "")
	if !validCode.MatchString(v) || technicalCode.MatchString(v) {
		return ""
	}
	if n, err := strconv.Atoi(v); err == nil {
		if len(v) == 4 && n >= 2020 && n <= 2035 {
			return ""
		}
		return v
	}
	if strings.ContainsAny(v, "0123456789") {
		return v
	}
	return ""
}

func candidateAt(s string, start, end int) string {
	if (start > 0 && codeAdjacent(s[start-1])) || (end < len(s) && codeAdjacent(s[end])) {
		return ""
	}
	left, right := s[max(0, start-32):start], s[end:min(len(s), end+16)]
	if decoyPrefix.MatchString(left) || secondsOrAmounts.MatchString(right) ||
		strings.HasSuffix(strings.TrimSpace(left), "$") || strings.HasSuffix(strings.TrimSpace(left), "¥") ||
		(strings.HasSuffix(left, ".") && len(left) > 1 && left[len(left)-2] >= '0' && left[len(left)-2] <= '9') {
		return ""
	}
	return normalizeCode(s[start:end])
}

func codeAdjacent(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.ContainsRune("-_@/+", rune(b))
}

func pickCandidate(s string) string {
	return scanCandidates(s, false)
}

func scanCandidates(s string, first bool) string {
	best, bestScore, ambiguous := "", 0, false
	subject, body, _ := strings.Cut(s, "\nBody: ")
	for index, part := range []string{subject, body} {
		labels := otpLabel.FindAllStringIndex(part, -1)
		if len(labels) == 0 {
			if index == 1 && best == "" {
				best = codeAtUnlabeledBodyStart(subject, body)
			}
			continue
		}
		for _, pos := range otpCandidate.FindAllStringIndex(part, -1) {
			start, end := pos[0], pos[1]
			code := candidateAt(part, start, end)
			if code == "" {
				continue
			}
			for _, label := range labels {
				score := scoreCandidate(part, start, end, label, code)
				if first && score > 0 {
					return code
				}
				switch {
				case score > bestScore:
					best, bestScore, ambiguous = code, score, false
				case score == bestScore && code != best:
					ambiguous = true
				}
			}
		}
	}
	if ambiguous {
		return ""
	}
	return best
}

func codeAtUnlabeledBodyStart(subject, body string) string {
	// 有些模板把用途写在主题里，正文首行只放码；不扫描这类正文的任意数字。
	if otpLabel.MatchString(subject) {
		pos := otpCandidate.FindStringIndex(body)
		if len(pos) == 2 && pos[0] == 0 && !notVerification.MatchString(body[pos[1]:]) {
			return candidateAt(body, pos[0], pos[1])
		}
	}
	return ""
}

func scoreCandidate(s string, start, end int, label []int, code string) int {
	var gap string
	var score int
	switch {
	case start >= label[1]:
		gap, score = s[label[1]:start], 90
	case end <= label[0]:
		gap, score = s[end:label[0]], 71
	default:
		return 0
	}
	if len(gap) > 53 || strings.ContainsAny(gap, "\n.!?。！？0123456789") || decoyGap.MatchString(gap) {
		return 0
	}
	if strings.Trim(gap, " \t:：-–—=()[]【】*") == "" {
		score += 20
	}
	if len(code) == 6 || strings.HasPrefix(strings.ToUpper(code), "G-") {
		score += 5
	}
	return score - len(gap)
}

func localMinutes(content string) int {
	if match := otpDuration.FindStringSubmatch(content); match != nil {
		n, _ := strconv.Atoi(match[1] + match[2])
		if n > 0 && n <= 1440 {
			return n
		}
	}
	return 0
}

func backedModelMinutes(content string, value *int) int {
	if local := localMinutes(content); local > 0 {
		return local
	}
	if value != nil && *value > 0 && *value <= 1440 {
		for _, match := range explicitMinutes.FindAllStringSubmatch(content, -1) {
			if n, _ := strconv.Atoi(match[1]); n == *value {
				return n
			}
		}
	}
	return 0
}
