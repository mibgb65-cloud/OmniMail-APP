package mcpserver

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/omniagent"
)

const omniTime = "2006-01-02 15:04:05.999 -07:00"

func omniActionDetail(g *GuardContext, call omniagent.WorkspaceCall, title string) (string, error) {
	if title == "" {
		title = omniActions[call.Name]
	}
	if title == "" {
		return "", nil
	}
	var args map[string]any
	if json.Unmarshal(call.Args, &args) != nil {
		return "", omniagent.ErrScope
	}
	if call.Name == "search_messages" && strings.TrimSpace(strField(args, "accountId")) == "" {
		title = "检索当前工作空间全部邮箱？"
		delete(args, "accountId")
	}
	if call.Name == "search_messages" && args["view"] == "subjects" && args["pageSize"] == nil {
		title += fmt.Sprintf("每批最多 %d 封，仅提供主题和邮件标识。", omniSubjectPageSize)
	}
	if call.Name == "get_thread" {
		args["mailId"] = args["id"]
		delete(args, "id")
	}
	if args["dryRun"] == true || args["previewOnly"] == true {
		title = "预览以下设置的匹配结果？"
	}
	if call.ReadOnly {
		title += "将按共享设置把结果提供给模型。"
	}
	if event := g.omniCalendar; event != nil {
		if call.Name == "upsert_calendar_event" {
			title = "修改日程《" + event.Title + "》？"
		} else {
			title = "修改待办《" + event.Title + "》的状态？"
		}
		title += "\n当前时间：" + time.UnixMilli(event.Start).Format(omniTime) + " 至 " + time.UnixMilli(event.End).Format(omniTime)
	}
	lines := []string{title}
	for _, field := range omniFields {
		val, ok := args[field.key]
		if !ok {
			continue
		}
		label := field.label
		if field.key == "title" && call.Name == "upsert_contact" {
			label = "职务"
		}
		lines = append(lines, label+"："+omniFieldValue(g, field.key, val))
		delete(args, field.key)
	}
	for _, name := range slices.Sorted(maps.Keys(args)) {
		raw, _ := json.Marshal(args[name])
		lines = append(lines, name+"："+string(raw))
	}
	return strings.Join(lines, "\n"), nil
}

func omniFieldValue(g *GuardContext, key string, value any) string {
	switch v := value.(type) {
	case map[string]any:
		raw, _ := json.Marshal(v)
		return string(raw)
	case []any:
		if len(v) == 0 {
			return "清空"
		}
		var values []string
		for _, item := range v {
			values = append(values, omniFieldValue(g, key, item))
		}
		if key == "mailIds" {
			return strings.Join(values, "\n")
		}
		return strings.Join(values, "、")
	case bool:
		states := map[string][2]string{"read": {"标为未读", "标为已读"}, "starred": {"取消标星", "标星"}, "completed": {"恢复未完成", "标为已完成"}, "isAllDay": {"否", "是"}}
		labels, known := states[key]
		if !known {
			labels = [2]string{"否", "是"}
		}
		if v {
			return labels[1]
		}
		return labels[0]
	case float64:
		switch key {
		case "days":
			if v == 0 {
				return "取消提醒"
			}
			return fmt.Sprintf("%d 天后仍未回复时提醒", int(v))
		case "snoozeUntilMs", "startAtMs", "endAtMs":
			if key == "snoozeUntilMs" && v == 0 {
				return "取消推迟"
			}
			return time.UnixMilli(int64(v)).Format(omniTime)
		default:
			return fmt.Sprintf("%.0f", v)
		}
	case string:
		if v == "" {
			return "（空）"
		}
		switch key {
		case "order":
			return firstNonEmpty(map[string]string{"asc": "最早优先", "desc": "最新优先"}[v], v)
		case "view":
			return firstNonEmpty(map[string]string{"subjects": "批量主题清单", "snippets": "邮件节选"}[v], v)
		case "field":
			return firstNonEmpty(map[string]string{"sender": "发件人", "recipient": "收件人", "subject": "主题", "any": "发件人、主题和正文"}[v], v)
		case "match":
			return firstNonEmpty(map[string]string{"any": "任一命中", "all": "全部命中"}[v], v)
		case "format", "mode":
			return firstNonEmpty(map[string]string{"text": "纯文本", "new": "新邮件", "reply": "回复", "reply-all": "回复全部", "forward": "转发"}[v], v)
		case "moveToFolder", "folder":
			return firstNonEmpty(map[string]string{"inbox": "收件箱", "trash": "回收站", "spam": "垃圾邮件", "archive": "归档"}[v], v)
		case "accountId", "defaultSendAccountId", "sourceAccountId", "accountScope":
			var email string
			if g.Session.DB.QueryRowContext(g.context(), `SELECT email FROM accounts WHERE id=?`, v).Scan(&email) == nil {
				return email + "（" + v + "）"
			}
		case "mailIds", "mailId", "replyToMailId":
			var subject, email string
			if classifyReadableMessage(g, v).Tier == ai.SensitiveNone && g.Session.DB.QueryRowContext(g.context(), `SELECT m.subject,a.email FROM messages m JOIN accounts a ON a.id=m.account_id WHERE m.id=?`, v).Scan(&subject, &email) == nil {
				return fmt.Sprintf("《%s》 · %s（%s）", firstNonEmpty(subject, "无主题"), email, v)
			}
		case "startTime", "endTime":
			if instant, err := time.Parse(time.RFC3339, v); err == nil {
				return instant.Format(omniTime)
			}
		}
	}
	return fmt.Sprint(value)
}
