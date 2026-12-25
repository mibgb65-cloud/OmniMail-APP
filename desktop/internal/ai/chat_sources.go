package ai

import (
	"context"
	"database/sql"
	"slices"
)

// 始终从与请求相同的邮件和共享范围取回原文。模型只能选择编号，不能提供或修改引文。
func (m ChatMemory) replaySources(ctx context.Context, db *sql.DB, mailID string, scope mailSharingScope, redact bool) []AiChatTurn {
	selected := map[int]chatSource{}
	for _, source := range m.lastSources {
		if source.Turn > 0 && source.Turn < m.Total && len(selected) < recallPairs {
			selected[source.Turn] = source
		}
	}
	for _, turn := range m.lastMatches {
		if _, found := selected[turn]; !found && turn > 0 && turn < m.Total && len(selected) < recallPairs {
			selected[turn] = chatSource{Turn: turn, Question: -1, Answer: -1}
		}
	}
	n := m.Total
	var turns []AiChatTurn
	err := visitChatHistory(ctx, db, mailID, scope, func(q AiChatTurn, saved storedChatTurn) {
		if source, ok := selected[n]; ok {
			a := saved.AiChatTurn
			if redact {
				q.Content = RedactOutgoingPrompt(q.Content)
				a.Content = RedactOutgoingPrompt(a.Content)
			}
			pair := source.excerpts(q, a)
			turns = append(turns, pair[1], pair[0])
		}
		n--
	})
	if err != nil || n != 0 {
		return nil
	}
	slices.Reverse(turns)
	return turns
}
