package omniagent

import (
	"encoding/json"
	"regexp"
	"strings"

	"omnimail/internal/ai"
)

var exactMailRef = regexp.MustCompile(`(?i)^[ms][1-9][0-9]*$`)

func (r *Run) resolveMailRef(id string) (string, bool) {
	trimmed := strings.TrimSpace(id)
	if mail, ok := r.mailByRef(trimmed); ok {
		return mail.ID, true
	}
	if trimmed != strings.ToUpper(trimmed) && exactMailRef.MatchString(trimmed) {
		if mail, ok := r.mailByRef(strings.ToUpper(trimmed)); ok {
			return mail.ID, true
		}
	}
	return id, false
}

func (r *Run) callKey(call ai.AgentCall) string {
	return Runtime{}.callKey(r, call)
}

func (rt Runtime) callKey(r *Run, call ai.AgentCall) string {
	if call.Name == "invalid_call" {
		key, _, _ := strings.Cut(call.ID, ".")
		return key
	}
	var args map[string]any
	if json.Unmarshal(call.Args, &args) != nil || args == nil {
		return call.Name + digest(args)
	}
	if id, ok := args["draftId"].(string); ok {
		if canonical := canonicalDraftID(id); canonical == "" {
			delete(args, "draftId")
		} else {
			args["draftId"] = canonical
		}
	}
	rt.normalizeMailArgs(r, call.Name, args)
	switch call.Name {
	case "create_draft":
		mode := strings.ToLower(strings.TrimSpace(stringArg(args, "mode")))
		if mode == "" {
			mode = "new"
		}
		args["mode"] = mode
		if mode == "new" {
			delete(args, "replyToMailId")
		}
		trimArg(args, "accountId")
		normalizeComposeCall(args)
	case "ui_open_compose_prefill":
		if draft, _ := args["draftId"].(string); draft != "" {
			delete(args, "mode")
			delete(args, "replyToMailId")
			delete(args, "accountId")
		} else {
			mode := strings.ToLower(strings.TrimSpace(stringArg(args, "mode")))
			if mode == "" {
				if strings.TrimSpace(stringArg(args, "replyToMailId")) != "" {
					mode = "reply"
				} else {
					mode = "new"
				}
			}
			args["mode"] = mode
			if mode == "new" {
				delete(args, "replyToMailId")
			}
			trimArg(args, "accountId")
		}
		normalizeComposeCall(args)
	case "get_message":
		if format, ok := args["format"].(string); ok && strings.EqualFold(strings.TrimSpace(format), "text") {
			delete(args, "format")
		}
		if offset, ok := args["offset"].(float64); ok && offset == 0 {
			delete(args, "offset")
		}
		if limit, ok := args["limit"].(float64); ok && limit == float64(TextPageSize) {
			delete(args, "limit")
		}
	case "upsert_calendar_event":
		normalizeCalendarCall(args)
	case "read_thread":
		if cursor, ok := args["cursor"].(string); ok && cursor == "" {
			delete(args, "cursor")
		}
		if _, ok := args["pageSize"].(float64); !ok {
			args["pageSize"] = float64(ThreadPageSize)
		}
	case "ui_navigate":
		route := strings.ToLower(strings.TrimSpace(stringArg(args, "route")))
		if route == "mail" {
			if id := strings.TrimSpace(stringArg(args, "mailId")); id != "" {
				args = map[string]any{"route": "mail", "mailId": rt.canonicalMailID(r, id)}
			} else {
				delete(args, "mailId")
				if route != "" {
					args["route"] = route
				}
			}
		} else if route != "" {
			args["route"] = route
		}
	}
	return call.Name + digest(args)
}

func (rt Runtime) normalizeMailArgs(r *Run, name string, args map[string]any) {
	for _, key := range []string{"mailId", "replyToMailId"} {
		if id, ok := args[key].(string); ok {
			if strings.TrimSpace(id) == "" {
				delete(args, key)
			} else {
				args[key] = rt.canonicalMailID(r, id)
			}
		}
	}
	if ids, ok := args["mailIds"].([]any); ok {
		for i, item := range ids {
			if id, ok := item.(string); ok {
				ids[i] = rt.canonicalMailID(r, id)
			}
		}
	}
	if name == "read_thread" || name == "get_thread" {
		if id, ok := args["id"].(string); ok {
			if strings.TrimSpace(id) == "" {
				delete(args, "id")
			} else {
				args["id"] = rt.canonicalMailID(r, id)
			}
		}
	}
}

func repeated(r *Run, res ai.AgentResponse) bool {
	return Runtime{}.repeated(r, res)
}

func (rt Runtime) repeated(r *Run, res ai.AgentResponse) bool {
	n := len(r.Rounds)
	if n < 2 {
		return false
	}
	a, b := r.Rounds[n-2].Calls, r.Rounds[n-1].Calls
	if invalidCalls(res.Calls) && invalidCalls(a) && invalidCalls(b) {
		return true
	}
	if len(res.Calls) != len(a) || len(a) != len(b) {
		return false
	}
	for i, call := range res.Calls {
		if call.Name == "request_input" || a[i].Result != b[i].Result ||
			rt.callKey(r, a[i]) != rt.callKey(r, b[i]) || rt.callKey(r, b[i]) != rt.callKey(r, call) {
			return false
		}
	}
	return true
}
