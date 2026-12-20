package mcpserver

import (
	"strings"

	"omnimail/internal/chatview"
	"omnimail/internal/events"
	"omnimail/internal/musemail"
	"omnimail/internal/outbox"
	"omnimail/internal/workbuddymail"
)

func appendTypedPreview(ev *events.AgentActivityPayload, result any) bool {
	switch item := result.(type) {
	case chatview.ChatConversationDetailDTO:
		ev.Title = item.Conversation.DisplayName
		previewConversation(ev, item.Messages)
	case chatview.ChatBubblePageDTO:
		previewConversation(ev, item.Messages)
	case musemail.ThreadDetailDTO:
		ev.Title = item.Subject
		if len(item.Messages) > 0 {
			ev.Preview = item.Messages[len(item.Messages)-1].BodyText
		}
	case workbuddymail.MessageDetailDTO:
		ev.Title, ev.Preview = item.Subject, item.PlainText
	case outbox.ComposeDraftState:
		ev.Title, ev.Preview = item.Subject, item.Body
	case map[string]any:
		switch rows := item["events"].(type) {
		case []mcpCalendarEventDTO:
			previewLabels(ev, rows, func(row mcpCalendarEventDTO) string { return row.Title })
		default:
			if conversations, ok := item["items"].([]chatview.ChatConversationItemDTO); ok {
				previewLabels(ev, conversations, func(row chatview.ChatConversationItemDTO) string { return row.DisplayName })
			} else {
				return false
			}
		}
	default:
		return false
	}
	return true
}

func previewConversation(ev *events.AgentActivityPayload, messages []chatview.ChatBubbleDTO) {
	count := len(messages)
	ev.Count = &count
	if count == 0 {
		return
	}
	last := messages[count-1]
	ev.MailID = last.ID
	ev.Preview = strings.Join(last.CleanParagraphs, "\n")
}

func previewLabels[T any](ev *events.AgentActivityPayload, rows []T, label func(T) string) {
	count := len(rows)
	ev.Count = &count
	var labels []string
	for _, row := range rows[:min(count, 6)] {
		labels = append(labels, activityText(label(row), 140))
	}
	ev.Preview = strings.Join(labels, "\n")
}
