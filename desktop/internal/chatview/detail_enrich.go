package chatview

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"omnimail/internal/search"
)

var (
	reQuestionPrefix = regexp.MustCompile(`^(?:\d+[.、)）]\s*|[①②③④⑤]\s*|[-*•]\s*)`)
	reDeadlineHint   = regexp.MustCompile(`(?:周[一二三四五六日天]|明天|今日|今天|本周|下周|\d{1,2}月\d{1,2}日|\d{1,2}[:：]\d{2}|EOD|before\s+\w+)`)
)

func buildConversationTopics(msgs []ChatBubbleDTO) []ChatTopicSummaryDTO {
	byKey := make(map[string]*ChatTopicSummaryDTO)
	var keys []string
	for _, m := range msgs {
		t, ok := byKey[m.TopicKey]
		if !ok {
			t = &ChatTopicSummaryDTO{TopicKey: m.TopicKey, ThreadID: m.ThreadID, Subject: m.NormalizedTopic}
			byKey[m.TopicKey] = t
			keys = append(keys, m.TopicKey)
		}
		t.MessageCount++
		if m.Unread {
			t.UnreadCount++
		}
		if m.SentAtUnixMs >= t.LastMsgAtUnixMs {
			t.LastMsgAtUnixMs = m.SentAtUnixMs
			t.LastTimeText = m.TimeText
			t.ThreadID = m.ThreadID
		}
	}
	out := make([]ChatTopicSummaryDTO, 0, len(keys))
	for _, k := range keys {
		out = append(out, *byKey[k])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastMsgAtUnixMs > out[j].LastMsgAtUnixMs })
	return out
}

func collectSharedAttachments(msgs []ChatBubbleDTO) []search.AttachmentDTO {
	seen := make(map[string]struct{})
	out := make([]search.AttachmentDTO, 0)
	for i := len(msgs) - 1; i >= 0; i-- {
		for _, a := range msgs[i].Attachments {
			dedupKey := strings.ToLower(a.Name) + "|" + fmt.Sprintf("%d", a.SizeBytes)
			if _, ok := seen[dedupKey]; ok {
				continue
			}
			seen[dedupKey] = struct{}{}
			out = append(out, a)
		}
	}
	return out
}

func extractPendingReplyCard(db *sql.DB, msgs []ChatBubbleDTO) *ChatPendingCardDTO {
	if len(msgs) == 0 {
		return nil
	}
	last := msgs[len(msgs)-1]
	if last.Direction != "in" {
		return nil
	}

	var questions []ChatPendingQuestionDTO
	deadline := ""

	var rawInsight string
	if db != nil && db.QueryRow(`SELECT insight_json FROM ai_insights WHERE message_id = ?`, last.ID).Scan(&rawInsight) == nil {
		var parsed struct {
			Deadlines []string `json:"deadlines"`
			Todos     []string `json:"todos"`
		}
		if json.Unmarshal([]byte(rawInsight), &parsed) == nil {
			if len(parsed.Deadlines) > 0 {
				deadline = strings.TrimSpace(parsed.Deadlines[0])
			}
			for i, td := range parsed.Todos {
				if clean := strings.TrimSpace(td); clean != "" && len(questions) < 4 {
					questions = append(questions, ChatPendingQuestionDTO{
						ID: fmt.Sprintf("%s-ai-%d", last.ID, i+1), Text: clean, SourceMailID: last.ID,
					})
				}
			}
		}
	}

	for _, p := range last.CleanParagraphs {
		if deadline == "" {
			if m := reDeadlineHint.FindString(p); m != "" {
				deadline = m
			}
		}
		if len(questions) >= 4 {
			break
		}
		if strings.Contains(p, "？") || strings.Contains(p, "?") {
			clean := strings.TrimSpace(reQuestionPrefix.ReplaceAllString(p, ""))
			if len([]rune(clean)) >= 4 && len([]rune(clean)) <= 120 {
				questions = append(questions, ChatPendingQuestionDTO{
					ID: fmt.Sprintf("%s-q-%d", last.ID, len(questions)+1), Text: clean, SourceMailID: last.ID,
				})
			}
		}
	}
	if len(questions) == 0 {
		return nil
	}
	return &ChatPendingCardDTO{MailID: last.ID, DeadlineText: deadline, Questions: questions}
}
