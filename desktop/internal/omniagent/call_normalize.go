package omniagent

import (
	"strings"
	"time"
)

func stringArg(args map[string]any, key string) string {
	value, _ := args[key].(string)
	return value
}

func trimArg(args map[string]any, key string) {
	if value, ok := args[key].(string); ok {
		if trimmed := strings.TrimSpace(value); trimmed == "" {
			delete(args, key)
		} else {
			args[key] = trimmed
		}
	}
}

func normalizeCalendarCall(args map[string]any) {
	isUpdate := strings.TrimSpace(stringArg(args, "uid")) != ""
	trimArg(args, "uid")
	trimArg(args, "accountId")
	trimArg(args, "title")
	for _, key := range []string{"timezone", "location", "meetingLink", "description"} {
		value, ok := args[key].(string)
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(value)
		if trimmed == "" && !isUpdate {
			delete(args, key)
		} else {
			args[key] = trimmed
		}
	}
	if value, ok := args["isAllDay"].(bool); ok && !value && !isUpdate {
		delete(args, "isAllDay")
	}
	for _, pair := range [][2]string{{"startAtMs", "startTime"}, {"endAtMs", "endTime"}} {
		if ms, ok := args[pair[0]].(float64); ok && ms > 0 {
			delete(args, pair[1])
			continue
		}
		raw, ok := args[pair[1]].(string)
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(raw)
		var ms int64
		if len(trimmed) == 10 {
			if parsed, err := time.ParseInLocation("2006-01-02", trimmed, time.Local); err == nil {
				ms = parsed.UnixMilli()
			}
		} else if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
			ms = parsed.UnixMilli()
		}
		if ms > 0 {
			delete(args, pair[0])
			args[pair[0]] = float64(ms)
			delete(args, pair[1])
		}
	}
}

func normalizeComposeCall(args map[string]any) {
	for _, key := range []string{"to", "cc", "bcc"} {
		if items, ok := args[key].([]any); ok && len(items) == 0 {
			delete(args, key)
		}
	}
	if subject, ok := args["subject"].(string); ok && strings.TrimSpace(subject) == "" {
		delete(args, "subject")
	}
}
