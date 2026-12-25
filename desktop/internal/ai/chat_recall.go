package ai

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// 英文按词、中文按相邻两字匹配，保留数字与型号，限制长问题的匹配成本。
func chatTerms(question string) map[string]bool {
	terms := make(map[string]bool)
	var word strings.Builder
	var previous rune
	flush := func() {
		if word.Len() >= 2 {
			terms[word.String()] = true
		}
		word.Reset()
	}
	for _, r := range strings.ToLower(question) {
		if len(terms) >= 48 {
			break
		}
		if unicode.Is(unicode.Han, r) {
			flush()
			if previous != 0 {
				terms[string([]rune{previous, r})] = true
			}
			previous = r
			continue
		}
		previous = 0
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	for _, common := range []string{"请问", "之前", "我们", "什么", "那个", "一下", "可以", "怎么", "多少", "还是", "这个", "的是", "the", "what", "was", "are", "we", "did", "that", "for", "in", "is", "of", "you", "to"} {
		delete(terms, common)
	}
	return terms
}

func matchChat(text string, terms map[string]bool) (score, first int) {
	if len(terms) == 0 {
		return 0, 0
	}
	lower := strings.ToLower(text)
	first = len(lower)
	bestWeight := 0
	for term := range terms {
		if offset := strings.Index(lower, term); offset >= 0 {
			weight := min(utf8.RuneCountInString(term), 8)
			score += weight
			if weight > bestWeight || (weight == bestWeight && offset < first) {
				first = offset
				bestWeight = weight
			}
		}
	}
	if score == 0 {
		return 0, 0
	}
	return score, utf8.RuneCountInString(lower[:first])
}

func sourceExcerpt(text string, terms map[string]bool, limit int, redact bool) string {
	if redact {
		text = RedactOutgoingPrompt(text)
	}
	score, pos := matchChat(text, terms)
	if score == 0 {
		return chatBookends(text, limit)
	}
	return chatExcerpt(text, pos, limit)
}

func chatExcerpt(text string, position, limit int) string {
	runes := []rune(text)
	if limit < 3 {
		return truncateRunes(text, max(0, limit))
	}
	if len(runes) <= limit {
		return text
	}
	start := min(max(0, position-limit/3), len(runes)-limit+2)
	end := start + limit - 2
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}

// 语义命中时问题可能和原文没有相同的字词。保留开头的主题和末尾的结论。
func chatBookends(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	head := limit / 2
	return string(runes[:head]) + "…" + string(runes[len(runes)-limit+head+1:])
}

var chatCorrection = regexp.MustCompile(`(?i)更正|改为|改到|改成|取消|作废|撤销|已完成|已改|纠正|correction|instead|cancelled|canceled|changed to|supersede`)

var chatDecision = regexp.MustCompile(`(?i)确定|确认|决定|约定|已改|改为|更正|截止|务必|必须|不要|取消|待办|待定|优先|偏好|记住|[0-9]+[年月日号点天周%]|confirmed|decided|deadline|agreed|instead|must|do not|prefer|remember|cancel`)

type chatPoint struct {
	User   string `json:"user,omitempty"`
	Text   string `json:"text"`
	Weight int    `json:"weight"`
}

// 每轮完成时只生成一次脱敏要点。旧数据缺少要点时仍可按需提取。
func chatHighlight(question, answer string) *chatPoint {
	compact := func(text string, limit int) (string, int) {
		text = strings.Join(strings.Fields(RedactOutgoingPrompt(text)), " ")
		if pos := chatCorrection.FindStringIndex(text); pos != nil {
			return chatExcerpt(text, utf8.RuneCountInString(text[:pos[0]]), limit), 1
		}
		if pos := chatDecision.FindStringIndex(text); pos != nil {
			return chatExcerpt(text, utf8.RuneCountInString(text[:pos[0]]), limit), 1
		}
		return chatBookends(text, limit), 0
	}
	q, qWeight := compact(question, 128)
	a, aWeight := compact(answer, 160)
	return &chatPoint{User: q, Text: q + " → " + a, Weight: qWeight*2 + aWeight}
}
