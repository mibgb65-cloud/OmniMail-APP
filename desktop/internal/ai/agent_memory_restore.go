package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// 挂起后按原有范围读取近期原文，复用已经核验的摘要与引用，避免重复请求模型。
func RestoreAgentContext(ctx context.Context, db *sql.DB, session, scope, question, raw string, count int) (string, error) {
	read := agentHistory(ctx, db, session, scope)
	m, err := collectMemory(question, true, read)
	if err != nil {
		return "", err
	}
	if m.Total != count {
		return "", fmt.Errorf("会话历史已变化")
	}
	if raw != "" {
		var trace chatTrace
		if err = json.Unmarshal([]byte(raw), &trace); err != nil {
			return "", err
		}
		if trace.Through > 0 {
			m.Notes, m.Summary, m.Through = trace.Notes, trace.Summary, trace.Through
		}
		for _, item := range trace.Changes {
			m.rememberCorrection(item.Replaces, item.Turn)
		}
		m.filterCorrections()
		if len(trace.Sources) > 0 {
			items := map[int]chatSource{}
			for _, item := range trace.Sources {
				items[item.Turn] = item
			}
			n := m.Total
			var related [][]AiChatTurn
			err = read(func(q AiChatTurn, a storedChatTurn) {
				i := n
				n--
				source, ok := items[i]
				if !ok {
					return
				}
				q.Content = RedactOutgoingPrompt(q.Content)
				a.Content = RedactOutgoingPrompt(a.Content)
				if i <= len(m.catalog) {
					related = append(related, source.excerpts(q, a.AiChatTurn))
					return
				}
				k := (i - len(m.catalog) - 1) * 2
				for j, offset := range []int{source.Question, source.Answer} {
					if offset < 0 || k+j >= len(m.Recent) {
						continue
					}
					full := q.Content
					if j == 1 {
						full = a.Content
					}
					m.Recent[k+j].Content = evidenceExcerpt(full, offset, len([]rune(m.Recent[k+j].Content)))
				}
			})
			if err != nil {
				return "", err
			}
			m.Related = nil
			for i := len(related) - 1; i >= 0; i-- {
				m.Related = append(m.Related, related[i]...)
			}
		}
		m.selectHighlights(trace.Matches)
	}
	return agentContext(m), nil
}

func agentContext(m ChatMemory) string {
	var text strings.Builder
	text.WriteString(m.background())
	for _, turn := range m.Recent {
		fmt.Fprintf(&text, "\n%s · %s", turn.Role, turn.Content)
	}
	return text.String()
}
