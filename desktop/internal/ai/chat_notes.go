package ai

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"omnimail/internal/config"
)

// 仅接受用户已经说过的原话。编号与相关问答共用同一封邮件、同一共享范围的时间线。
type ChatMemoryNote struct {
	Turn     int    `json:"turn"`
	Kind     string `json:"kind"`
	Quote    string `json:"quote"`
	Replaces int    `json:"replaces,omitempty"`
}

const maxChatNotes = 8

func (n ChatMemoryNote) valid(through int) bool {
	switch n.Kind {
	case "decision", "constraint", "pending":
		return n.Turn > 0 && n.Turn <= through && n.Replaces >= 0 && n.Replaces < n.Turn &&
			n.Quote != "" && config.ValidAiText(n.Quote, 96)
	}
	return false
}

func normalizeQuote(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// 模型只负责定位。取回完整句子，避免截掉“不”“仅在……时”等条件。
func quotedSentence(user, quote string) string {
	start := strings.Index(user, quote)
	if start < 0 || quote == "" {
		return ""
	}
	const stops = "。！？!?；;"
	left := strings.LastIndexAny(user[:start], stops)
	if left < 0 {
		left = 0
	} else {
		_, size := utf8.DecodeRuneInString(user[left:])
		left += size
	}
	end := start + len(quote)
	right := len(user)
	if offset := strings.IndexAny(user[end:], stops); offset >= 0 {
		right = end + offset
	}
	sentence := strings.TrimSpace(user[left:right])
	if strings.Contains(sentence, "…") || !config.ValidAiText(sentence, 128) {
		return ""
	}
	return sentence
}

// 只用本次实际提供给模型的用户片段核对。越界编号、伪造引文、助手建议都不能更改上一版记录。
type correction struct {
	Turn     int `json:"turn"`
	Replaces int `json:"replaces"`
}

func (m *ChatMemory) mergeNotes(proposed []ChatMemoryNote, through int) []ChatMemoryNote {
	active := slices.Clone(m.Notes)
	if len(proposed) > summaryBatch {
		return active
	}
	slices.SortStableFunc(proposed, func(a, b ChatMemoryNote) int { return cmp.Compare(a.Turn, b.Turn) })
	for _, n := range proposed {
		n.Quote = normalizeQuote(n.Quote)
		if !n.valid(through) || n.Turn <= m.Through || n.Turn > len(m.userExcerpts) {
			continue
		}
		n.Quote = quotedSentence(m.userExcerpts[n.Turn-1], n.Quote)
		if n.Quote == "" {
			continue
		}
		if slices.ContainsFunc(active, func(item ChatMemoryNote) bool { return item.Turn == n.Turn }) {
			continue
		}
		if n.Replaces > 0 && !slices.ContainsFunc(active, func(item ChatMemoryNote) bool { return item.Turn == n.Replaces }) {
			continue
		}
		m.rememberCorrection(n.Replaces, n.Turn)
		active = slices.DeleteFunc(active, func(item ChatMemoryNote) bool {
			return item.Turn == n.Replaces || item.Quote == n.Quote
		})
		active = append(active, n)
	}
	return active[max(0, len(active)-maxChatNotes):]
}
