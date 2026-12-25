package ai

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"omnimail/internal/config"
)

// 位置基于脱敏后的原文。无需额外保存模型返回的检索词或历史副本。
type chatSource struct {
	Turn     int `json:"turn"`
	Question int `json:"question"`
	Answer   int `json:"answer"`
}

func searchPhrases(phrases []string) map[string]bool {
	terms := make(map[string]bool)
	for _, phrase := range phrases {
		term := strings.ToLower(strings.TrimSpace(phrase))
		if utf8.RuneCountInString(term) >= 2 && config.ValidAiText(term, 48) {
			terms[term] = true
		}
		if len(terms) >= 5 {
			break
		}
	}
	return terms
}

func locateChatText(content string, terms, phrases map[string]bool, redact bool) (string, int) {
	if redact {
		content = RedactOutgoingPrompt(content)
	}
	if score, offset := matchChat(content, phrases); score > 0 {
		return content, offset
	}
	if score, offset := matchChat(content, terms); score > 0 {
		return content, offset
	}
	return content, -1
}

func evidenceExcerpt(text string, position, limit int) string {
	if position < 0 || position >= utf8.RuneCountInString(text) {
		return chatBookends(text, limit)
	}
	return chatExcerpt(text, position, limit)
}

func (s chatSource) excerpts(q, a AiChatTurn) []AiChatTurn {
	q.Content = fmt.Sprintf("#%d · %s", s.Turn, evidenceExcerpt(q.Content, s.Question, 380))
	a.Content = evidenceExcerpt(a.Content, s.Answer, 620)
	return []AiChatTurn{q, a}
}

// 一次命中多个概念时，单独命中一个通用词的其他项目不能补作引文。
func phraseScore(question, answer string, phrases map[string]bool) int {
	q, a := strings.ToLower(question), strings.ToLower(answer)
	hits, weight := 0, 0
	for term := range phrases {
		if strings.Contains(q, term) {
			hits++
			weight += 2
		} else if strings.Contains(a, term) {
			hits++
			weight++
		}
	}
	return hits*100 + weight
}

// 模型提供语义编号，短语用于从未列出的历史中定位原文。
func (m *ChatMemory) resolveSources(ctx context.Context, db *sql.DB, req AskMailRequest, scope mailSharingScope, redact bool, matches []int, words []string, trace *chatTrace) {
	read := func(visit func(AiChatTurn, storedChatTurn)) error {
		return visitChatHistory(ctx, db, req.MailID, scope, visit)
	}
	m.selectSources(read, req.Question, redact, matches, words, trace)
}

func (m *ChatMemory) selectSources(read historyReader, question string, redact bool, matches []int, words []string, trace *chatTrace) {
	matches = m.activeMatches(matches)
	phrases := searchPhrases(words)
	if len(matches) == 0 && len(phrases) == 0 {
		m.selectHighlights(m.localMatches)
		return
	}
	selected := make(map[int]memoryCandidate)
	var related []memoryCandidate
	n := m.Total
	err := read(func(q AiChatTurn, saved storedChatTurn) {
		turn := n
		n--
		if m.currentTurn(turn) != turn || (turn > len(m.catalog) && !slices.Contains(m.clipped, turn)) {
			return
		}
		item := memoryCandidate{position: turn, question: q, answer: saved.AiChatTurn}
		if slices.Contains(matches, turn) {
			selected[turn] = item
		}
		if len(matches) >= recallPairs || len(phrases) == 0 {
			return
		}
		item.score = phraseScore(q.Content, saved.Content, phrases)
		if item.score > 0 {
			related = addCandidate(related, item, recallPairs)
		}
	})
	if err != nil || n != 0 {
		trace.LocalOnly = true
		return
	}
	for _, item := range related {
		if len(matches) >= recallPairs || item.score/100 < related[0].score/100 {
			break
		}
		if slices.Contains(matches, item.position) {
			continue
		}
		selected[item.position] = item
		matches = append(matches, item.position)
	}
	if len(matches) == 0 {
		m.selectHighlights(m.localMatches)
		return
	}
	trace.Matches = slices.Clone(matches)
	slices.Sort(matches)
	m.Related = nil
	terms := chatTerms(question)
	for _, turn := range matches {
		item := selected[turn]
		source := chatSource{Turn: turn}
		item.question.Content, source.Question = locateChatText(item.question.Content, terms, phrases, redact)
		item.answer.Content, source.Answer = locateChatText(item.answer.Content, terms, phrases, redact)
		if turn > len(m.catalog) {
			index := (turn - len(m.catalog) - 1) * 2
			for i, content := range []string{item.question.Content, item.answer.Content} {
				offset := source.Question
				if i == 1 {
					offset = source.Answer
				}
				if offset >= 0 {
					recent := &m.Recent[index+i]
					recent.Content = evidenceExcerpt(content, offset, utf8.RuneCountInString(recent.Content))
				}
			}
		} else {
			m.Related = append(m.Related, source.excerpts(item.question, item.answer)...)
		}
		if slices.Contains(trace.Matches, turn) {
			trace.Sources = append(trace.Sources, source)
		}
	}
	m.selectHighlights(matches)
}
