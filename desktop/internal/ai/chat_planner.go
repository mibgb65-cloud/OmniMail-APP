package ai

import (
	"encoding/json"
	"fmt"
	"slices"
	"unicode/utf8"
)

const (
	summaryBatch      = 24
	plannerChars      = 22000
	plannerCandidates = 64
)

type plannerInput struct {
	Question   string           `json:"question"`
	Recent     []string         `json:"recent"`
	Summary    string           `json:"previousSummary"`
	Notes      []ChatMemoryNote `json:"previousNotes,omitempty"`
	Update     []string         `json:"update"`
	Candidates []string         `json:"candidates"`
	Index      []string         `json:"index"`
	Local      []string         `json:"local,omitempty"`
	Clipped    []int            `json:"clipped,omitempty"`
	Partial    bool             `json:"partial"`
}

// 按 JSON 编码后的实际字符数分配空间，保留原问题和最近上下文，保证更新区间连续。
func (m ChatMemory) semanticInput(question string) (string, map[int]bool, int) {
	notes := slices.Clone(m.Notes)
	for i := range notes {
		notes[i].Quote = redactHistoryPrompt(notes[i].Quote)
	}
	input := plannerInput{
		Question: chatBookends(RedactOutgoingPrompt(question), 1500), Summary: redactHistoryPrompt(m.Summary), Notes: notes,
		Clipped: m.clipped, Update: []string{}, Candidates: []string{}, Index: []string{},
	}
	for _, turn := range m.Recent[max(0, len(m.Recent)-4):] {
		input.Recent = append(input.Recent, turn.Role+" · "+chatBookends(redactHistoryPrompt(turn.Content), 220))
	}
	size := len(m.catalog)
	allowed := make(map[int]bool)
	for _, n := range m.localMatches {
		if text := m.matchExcerpts[n]; text != "" {
			input.Local = append(input.Local, text)
		}
	}
	base, _ := json.Marshal(input)
	if utf8.RuneCount(base) > plannerChars-2000 {
		input.Local = nil
		base, _ = json.Marshal(input)
	}
	remaining := plannerChars - utf8.RuneCount(base)
	if remaining < 0 {
		return "", allowed, m.Through
	}
	add := func(n int, text string, dst *[]string) bool {
		label := fmt.Sprintf("#%d %s", n, text)
		raw, _ := json.Marshal(label)
		cost := utf8.RuneCount(raw) + 1
		if cost > remaining {
			return false
		}
		remaining -= cost
		*dst = append(*dst, label)
		allowed[n] = true
		return true
	}
	through := m.Through
	if through == 0 || size-through >= 6 || m.hasCorrection(through) {
		for through < min(size, m.Through+summaryBatch) {
			if !add(through+1, m.catalog[through], &input.Update) {
				break
			}
			through++
		}
	}
	candidate := func(n int) {
		n = m.currentTurn(n)
		if n > 0 && n <= size && !allowed[n] && len(allowed) < plannerCandidates {
			add(n, m.catalog[n-1], &input.Candidates)
		}
	}
	for _, n := range m.localMatches {
		candidate(n)
	}
	for _, note := range m.Notes {
		candidate(note.Turn)
	}
	// 留出位置给尚未归入摘要的用户决定、限制与最近更正。
	for _, item := range m.points {
		if item.score >= 2 {
			candidate(m.Total - item.position + 1)
		}
	}
	for n := range min(6, size) {
		candidate(n + 1)
		candidate(size - n)
	}
	for _, n := range m.distinctTurns((plannerCandidates - len(allowed)) / 2) {
		candidate(n)
	}
	slots := plannerCandidates - len(allowed)
	for i := range slots {
		candidate(1 + i*size/slots)
	}
	for n := size; n > 0 && len(allowed) < plannerCandidates && remaining >= 12; n-- {
		candidate(n)
	}
	remaining = min(6000, remaining)
	for n := size; n > 0 && remaining > 0; n-- {
		if allowed[n] || m.currentTurn(n) != n {
			continue
		}
		topic := m.topics[n]
		if topic == "" {
			topic = chatBookends(m.catalog[n-1], 24)
		}
		if !add(n, topic, &input.Index) {
			break
		}
	}
	input.Partial = size > len(allowed) || len(m.clipped) > 0
	data, _ := json.Marshal(input)
	return string(data), allowed, through
}

func (m ChatMemory) hasCorrection(through int) bool {
	for i := through; i < len(m.userExcerpts); i++ {
		if chatCorrection.MatchString(m.userExcerpts[i]) {
			return true
		}
	}
	return false
}

func (m ChatMemory) needsRecall() bool { return len(m.catalog) > 0 || len(m.clipped) > 0 }
