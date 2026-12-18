package mcpserver

import (
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/events"
)

// 同一工具可同时读取多份资料，调用 ID 只在本轮预览中配对。
func (m *Manager) startAgentActivity(g *GuardContext, tool string, raw json.RawMessage, started time.Time) func(any, string, string) {
	lease := g.InternalLease
	if m.bus == nil || lease == nil || lease.AgentTurnID == "" || lease.AgentSessionID == "" {
		return func(any, string, string) {}
	}
	event := events.AgentActivityPayload{
		ProfileID: g.Session.Meta.ID, SessionID: lease.AgentSessionID, TurnID: lease.AgentTurnID,
		CallID: newSessionID(), Tool: tool, Status: "running", StartedAt: started.UnixMilli(),
	}
	var args struct{ AttachmentID, Path, Resource, MailID, ID string }
	if json.Unmarshal(raw, &args) == nil {
		switch tool {
		case "read_attachment":
			if validInputText(args.AttachmentID, 128) {
				_ = g.Session.DB.QueryRowContext(g.context(), `SELECT filename,message_id FROM attachments WHERE id=?`, args.AttachmentID).Scan(&event.Title, &event.MailID)
			}
		case "read_knowledge_file":
			if args.Path != "" && validInputText(args.Path, 4096) {
				event.Title = filepath.Base(args.Path)
			}
		case "get_message", "get_thread":
			target := firstNonEmpty(args.MailID, args.ID)
			if target != "" && validInputText(target, 128) {
				_ = g.Session.DB.QueryRowContext(g.context(), `SELECT id,subject FROM messages WHERE id=?`, target).Scan(&event.MailID, &event.Title)
			}
		case "read_business_data":
			for _, item := range businessSources() {
				if item.Name == args.Resource {
					event.Title = item.Description
					break
				}
			}
		}
	}
	event.Title = activityText(event.Title, 160)
	m.bus.Emit(events.AgentActivity, event)
	return func(result any, status, code string) {
		if g.context().Err() != nil || g.Session.Ctx.Err() != nil {
			return
		}
		event.Status, event.ErrorCode = status, code
		event.DurationMs = max(1, time.Since(started).Milliseconds())
		appendActivityResult(&event, result)
		event.Title = activityText(event.Title, 160)
		event.Preview = activityText(event.Preview, 1200)
		m.bus.Emit(events.AgentActivity, event)
	}
}

func activityText(value string, limit int) string {
	value = strings.TrimSpace(value)
	count := 0
	for i := range value {
		if count >= limit {
			return value[:i] + "…"
		}
		count++
	}
	return value
}

func field(row map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := row[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func appendActivityResult(ev *events.AgentActivityPayload, result any) {
	if file, ok := result.(materialResult); ok {
		ev.Title = field(file.Data, "name")
		ev.MailID = field(file.Data, "mailId")
		ev.Preview = field(file.Data, "text", "notice")
		if len(file.Media) > 0 && file.Media[0].Type == "image" {
			media := file.Media[0]
			if len(media.Data) < 256<<10 {
				ev.Image = "data:" + media.MimeType + ";base64," + media.Data
			} else if ev.Tool == "read_attachment" {
				ev.Image = "/omnimail-attachment/" + url.PathEscape(field(file.Data, "attachmentId"))
			}
		}
		return
	}
	if appendTypedPreview(ev, result) {
		return
	}
	row, ok := result.(map[string]any)
	if !ok {
		return
	}
	switch ev.Tool {
	case "get_workspace_context":
		ev.Title = field(row, "selectedMailSubject")
		ev.MailID = field(row, "selectedMailId")
		ev.Preview = field(row, "selectedMailSender")
	case "get_thread", "get_message":
		ev.Title, ev.MailID = field(row, "subject"), field(row, "id")
		ev.Preview = field(row, "bodyText")
		if messages, ok := row["messages"].([]map[string]any); ok {
			for _, message := range messages {
				if field(message, "id") == ev.MailID {
					ev.Preview = field(message, "bodyText")
					break
				}
			}
		}
	default:
		for _, key := range []string{"items", "contacts", "resources"} {
			if items, ok := row[key].([]map[string]any); ok {
				count := len(items)
				ev.Count = &count
				var lines []string
				for _, item := range items[:min(6, len(items))] {
					if label := field(item, "subject", "name", "title", "description", "email", "target"); label != "" {
						lines = append(lines, activityText(label, 140))
					}
				}
				ev.Preview = strings.Join(lines, "\n")
				break
			}
		}
	}
}
