package ai

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// 历史按字符核算，当前提问、个人偏好和邮件正文各有独立上限。
const historyChars = 13200

func (m ChatMemory) background() string {
	remaining := historyChars
	for _, turn := range m.Recent {
		remaining -= utf8.RuneCountInString(turn.Content)
	}
	var out strings.Builder
	add := func(block string) bool {
		size := utf8.RuneCountInString(block)
		if size > remaining {
			return false
		}
		remaining -= size
		out.WriteString(block)
		return true
	}
	if len(m.Notes) > 0 {
		add("[用户原话，编号越大时间越晚，近期对话和本次要求优先]\n")
		for _, note := range m.Notes {
			label := fmt.Sprintf("#%d", note.Turn)
			if note.Replaces > 0 {
				label += fmt.Sprintf(" 更新了 #%d", note.Replaces)
			}
			add(fmt.Sprintf("%s %s · %s\n", label, note.Kind, note.Quote))
		}
	}
	if len(m.Related) > 0 || len(m.Highlights) > 0 {
		add("[早期问答节选，仅作背景，编号越大时间越晚，均早于近期对话]\n")
	}
	for i := 0; i+1 < len(m.Related); i += 2 {
		pair := "user · " + m.Related[i].Content + "\nassistant · " + m.Related[i+1].Content + "\n"
		add(pair)
	}
	if m.Summary != "" {
		add(fmt.Sprintf("[Omni AI 自动总结，截至第 %d 轮]\n%s\n", m.Through, m.Summary))
	}
	for i := len(m.Highlights) - 1; i >= 0; i-- {
		add(m.Highlights[i] + "\n")
	}
	return redactHistoryTokens(out.String())
}
