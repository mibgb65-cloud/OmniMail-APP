package ai

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"unicode/utf8"
)

// 限制历史正文的总字符量，短对话可以容纳更多轮次，长对话为早期要点和检索留出空间。
const (
	recentChars    = 8000
	recentPairs    = 12
	recallPairs    = 3
	highlightCount = 8
)

type ChatMemory struct {
	Notes       []ChatMemoryNote `json:"notes,omitempty"`
	NeedsLookup bool             `json:"needsLookup,omitempty"`
	LocalOnly   bool             `json:"localOnly,omitempty"`
	Summary     string           `json:"summary,omitempty"`
	Through     int              `json:"through,omitempty"`
	LastRecall  []AiChatTurn     `json:"lastRecall,omitempty"`
	Recent      []AiChatTurn     `json:"recent"`
	Highlights  []string         `json:"highlights"`
	Related     []AiChatTurn     `json:"related"`
	Total       int              `json:"total"`

	// 仅在后端使用。编号在同一共享范围内从最早的一轮开始，追加问答不会改变旧编号。
	catalog       []string
	userExcerpts  []string
	lastSources   []chatSource
	clipped       []int
	localMatches  []int
	matchExcerpts map[int]string
	lastMatches   []int
	topics        map[int]string
	points        []memoryCandidate
	replaced      map[int]int
}

type memoryCandidate struct {
	position, score  int
	question, answer AiChatTurn
	highlight        string
}

// 候选按得分排序，相同得分优先保留更近的轮次，限制扫描时的内存占用。
func addCandidate(items []memoryCandidate, item memoryCandidate, limit int) []memoryCandidate {
	for i, other := range items {
		if item.score > other.score {
			items = slices.Insert(items, i, item)
			return items[:min(len(items), limit)]
		}
	}
	if len(items) < limit {
		return append(items, item)
	}
	return items
}

func buildChatMemory(ctx context.Context, db *sql.DB, mailID string, scope mailSharingScope, question string, redact bool) (ChatMemory, error) {
	return collectMemory(question, redact, func(visit func(AiChatTurn, storedChatTurn)) error {
		return visitChatHistory(ctx, db, mailID, scope, visit)
	})
}

type historyReader func(func(AiChatTurn, storedChatTurn)) error

func collectMemory(question string, redact bool, history historyReader) (ChatMemory, error) {
	var memory ChatMemory
	terms := chatTerms(question)
	remaining := recentChars
	var related, highlights []memoryCandidate
	// 排序在本机完成，只对入选的问答原文执行整段脱敏，再围绕匹配位置节选。
	excerpt := func(text string, limit int) string {
		return sourceExcerpt(text, terms, limit, redact)
	}
	err := history(func(q AiChatTurn, saved storedChatTurn) {
		a, point := saved.AiChatTurn, saved.Highlight
		memory.Total++
		if note := saved.Memory; note != nil {
			for _, change := range note.Changes {
				memory.rememberCorrection(change.Replaces, change.Turn)
			}
			for _, entry := range note.Notes {
				memory.rememberCorrection(entry.Replaces, entry.Turn)
			}
			if memory.Total == 1 {
				memory.lastMatches = note.Matches
				memory.lastSources = note.Sources
				memory.LocalOnly = note.LocalOnly
			}
			if memory.Summary == "" && note.Through > 0 {
				memory.Summary, memory.Through = note.Summary, note.Through
				memory.Notes = note.Notes
			}
			if len(note.Topics) > 0 && len(note.Topics) <= min(note.Through, summaryBatch) {
				if memory.topics == nil {
					memory.topics = make(map[int]string)
				}
				for i, topic := range note.Topics {
					memory.topics[note.Through-len(note.Topics)+i+1] = topic
				}
			}
		}
		if memory.Total <= recentPairs && remaining >= 512 {
			if redact {
				q.Content = RedactOutgoingPrompt(q.Content)
				a.Content = RedactOutgoingPrompt(a.Content)
			}
			qLimit := min(1800, remaining/2)
			clipped := utf8.RuneCountInString(q.Content) > qLimit
			q.Content = sourceExcerpt(q.Content, terms, qLimit, false)
			remaining -= utf8.RuneCountInString(q.Content)
			aLimit := min(2200, remaining)
			clipped = clipped || utf8.RuneCountInString(a.Content) > aLimit
			a.Content = sourceExcerpt(a.Content, terms, aLimit, false)
			remaining -= utf8.RuneCountInString(a.Content)
			if clipped {
				memory.clipped = append(memory.clipped, memory.Total)
			}
			memory.Recent = append(memory.Recent, a, q)
			return
		}
		qScore, _ := matchChat(q.Content, terms)
		aScore, _ := matchChat(a.Content, terms)
		if score := qScore*2 + aScore; score > 0 {
			related = addCandidate(related, memoryCandidate{position: memory.Total, score: score, question: q, answer: a}, recallPairs)
		}
		if point == nil || point.User == "" {
			point = chatHighlight(q.Content, a.Content)
		}
		memory.userExcerpts = append(memory.userExcerpts, point.User)
		memory.catalog = append(memory.catalog, point.Text)
		for _, item := range highlights {
			if item.highlight == point.Text {
				return
			}
		}
		highlights = addCandidate(highlights, memoryCandidate{position: memory.Total, score: point.Weight, highlight: point.Text}, highlightCount+recallPairs)
	})
	if err != nil {
		return ChatMemory{}, err
	}
	for i, position := range memory.clipped {
		memory.clipped[i] = memory.Total - position + 1
	}
	slices.Reverse(memory.Recent)
	slices.Reverse(memory.catalog)
	slices.Reverse(memory.userExcerpts)
	if memory.Through >= memory.Total || memory.Through <= 0 {
		memory.Summary, memory.Through, memory.Notes = "", 0, nil
	}
	for _, item := range related {
		memory.localMatches = append(memory.localMatches, memory.Total-item.position+1)
	}
	olderFirst := func(a, b memoryCandidate) int { return b.position - a.position }
	slices.SortFunc(related, olderFirst)
	for _, item := range related {
		item.question.Content = fmt.Sprintf("#%d · %s", memory.Total-item.position+1, excerpt(item.question.Content, 380))
		item.answer.Content = excerpt(item.answer.Content, 620)
		memory.Related = append(memory.Related, item.question, item.answer)
		if memory.matchExcerpts == nil {
			memory.matchExcerpts = make(map[int]string)
		}
		number := memory.Total - item.position + 1
		memory.matchExcerpts[number] = RedactOutgoingPrompt(item.question.Content + " → " + item.answer.Content)
	}
	memory.filterCorrections()
	memory.NeedsLookup = memory.needsRecall()
	memory.points = highlights
	memory.selectHighlights(memory.localMatches)
	return memory, nil
}

// 已总结或已引用原文的轮次无需再次作为要点出现，把空间留给尚未整理的新更正。
func (m *ChatMemory) selectHighlights(matches []int) {
	m.Highlights = nil
	var numbers []int
	for _, item := range m.points {
		n := m.Total - item.position + 1
		if n > m.Through && m.currentTurn(n) == n && !slices.Contains(matches, n) {
			numbers = append(numbers, n)
			if len(numbers) == highlightCount {
				break
			}
		}
	}
	slices.Sort(numbers)
	for _, n := range numbers {
		m.Highlights = append(m.Highlights, fmt.Sprintf("#%d · %s", n, m.catalog[n-1]))
	}
}
