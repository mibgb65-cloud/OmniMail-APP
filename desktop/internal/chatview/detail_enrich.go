package chatview

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/search"
)

var (
	reQuestionPrefix = regexp.MustCompile(`^(?:\d+[.、)）]\s*|[①②③④⑤]\s*|[-*•]\s*)`)
	reDeadlineHint   = regexp.MustCompile(`(?:周[一二三四五六日天]|明天|今日|今天|本周|下周|\d{1,2}月\d{1,2}日|\d{1,2}[:：]\d{2}|EOD|before\s+\w+)`)
	reInlineURL      = regexp.MustCompile(`https?://\S+`)
	reFalseQuestion  = regexp.MustCompile(`(?i)\b(?:need\s+help|unsubscribe|privacy\s+policy|view\s+in\s+browser|forgot\s+password|trouble\s+viewing|contact\s+us)\b|→|->`)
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

	if len(questions) == 0 && len(last.CleanParagraphs) <= 16 {
		for _, p := range last.CleanParagraphs {
			withoutURL := strings.TrimSpace(reInlineURL.ReplaceAllString(reAngleURL.ReplaceAllString(p, ""), ""))
			if withoutURL == "" || reFalseQuestion.MatchString(withoutURL) {
				continue
			}
			if deadline == "" {
				if m := reDeadlineHint.FindString(withoutURL); m != "" {
					deadline = m
				}
			}
			if len(questions) >= 4 {
				break
			}
			if strings.Contains(withoutURL, "？") || strings.Contains(withoutURL, "?") {
				clean := strings.TrimSpace(reQuestionPrefix.ReplaceAllString(withoutURL, ""))
				if n := len([]rune(clean)); n >= 4 && n <= 110 {
					questions = append(questions, ChatPendingQuestionDTO{
						ID: fmt.Sprintf("%s-q-%d", last.ID, len(questions)+1), Text: clean, SourceMailID: last.ID,
					})
				}
			}
		}
	}
	if len(questions) == 0 {
		return nil
	}
	return &ChatPendingCardDTO{MailID: last.ID, DeadlineText: deadline, Questions: questions}
}

func formatSimpleAddrs(rawJSON string) string {
	var list []mailproto.EmailAddress
	_ = json.Unmarshal([]byte(rawJSON), &list)
	var parts []string
	for _, a := range list {
		if strings.TrimSpace(a.Name) != "" {
			parts = append(parts, strings.TrimSpace(a.Name))
		} else if strings.TrimSpace(a.Email) != "" {
			parts = append(parts, strings.TrimSpace(a.Email))
		}
	}
	return strings.Join(parts, ", ")
}

func splitPlainLines(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(l); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func queryIDsBySQL(db *sql.DB, sqlStr string, args ...any) []string {
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}
