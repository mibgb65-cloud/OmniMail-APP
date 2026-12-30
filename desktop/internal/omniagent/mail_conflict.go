package omniagent

import (
	"encoding/json"
	"strings"

	"omnimail/internal/ai"
)

func (rt Runtime) conflictingMailTarget(r *Run, calls []ai.AgentCall) bool {
	f := r.Followup
	if f == nil || f.Single != nil && !*f.Single || len(f.Focus) == 0 {
		return false
	}
	single := f.aboutOne() || len(f.Focus) == 1
	for _, call := range calls {
		if call.Name == "read_selected_mail" {
			continue
		}
		var in struct {
			Route, Folder, SearchQuery, MailID, ReplyToMailID, Ref, ID, Mode, DraftID string
			MailIDs                                                                   []string
		}
		if json.Unmarshal(call.Args, &in) != nil {
			continue
		}
		// 旧调用未声明指代范围时，只检查会直接改变阅读区的定位动作。
		if call.Name == "ui_navigate" && strings.EqualFold(strings.TrimSpace(in.Route), "mail") {
			if strings.TrimSpace(in.MailID) == "" {
				if listNavigationPrompt(r.Prompt) {
					continue
				}
				return true
			}
		} else if !single {
			continue
		}
		ids := append([]string(nil), in.MailIDs...)
		if in.MailID != "" && (call.Name != "ui_navigate" || strings.EqualFold(strings.TrimSpace(in.Route), "mail")) {
			ids = append(ids, in.MailID)
		}
		if in.ReplyToMailID != "" && replyTargetUsed(call.Name, in.Mode, in.DraftID) {
			ids = append(ids, in.ReplyToMailID)
		}
		if in.Ref != "" && (call.Name == "reply_preview" || call.Name == "get_thread") {
			if src, ok := r.sourceByRef(in.Ref); !ok || src.Kind == "mail" {
				ids = append(ids, in.Ref)
			}
		}
		if in.ID != "" && (call.Name == "read_thread" || call.Name == "get_thread") {
			ids = append(ids, in.ID)
		}
		for _, id := range ids {
			resolved := rt.canonicalMailID(r, id)
			ref := ""
			for _, item := range r.Progress.Sources {
				if item.Kind == "mail" && item.ID == resolved {
					ref = item.Ref
					break
				}
			}
			if ref == "" {
				ref = r.knownMailRef(id)
			}
			if !single && ref != "" && (f.Clarified || r.readRef(ref)) {
				continue
			}
			if len(f.Focus) != 1 {
				return true
			}
			focus, ok := r.mailByRef(f.Focus[0])
			if !ok {
				return true
			}
			if resolved == focus.ID {
				continue
			}
			return true
		}
	}
	return false
}

func replyTargetUsed(name, mode, draftID string) bool {
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch name {
	case "create_draft":
		return mode != "" && mode != "new"
	case "ui_open_compose_prefill":
		return strings.TrimSpace(draftID) == "" && mode != "new"
	}
	return true
}
