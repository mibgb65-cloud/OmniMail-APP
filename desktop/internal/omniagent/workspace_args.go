package omniagent

import (
	"encoding/json"
	"slices"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

// 代号只能用于本次任务的对应字段，失效后要求重新读取。
func (rt Runtime) workspaceArgs(r *Run, c ai.AgentCall) (json.RawMessage, error) {
	var args map[string]any
	if json.Unmarshal(c.Args, &args) != nil {
		return nil, errArguments
	}
	threadAnchor := false
	for _, field := range []string{"peerKey", "cursor", "peerEmail", "uid", "attachmentId", "id"} {
		kind := field
		if field == "id" {
			switch {
			case c.Name == "read_thread":
				kind = "threadId"
			case c.Name == "read_business_data" && (args["resource"] == "calendar" || args["resource"] == "todos"):
				kind = "uid"
			default:
				continue
			}
		}
		key, _ := args[field].(string)
		if kind == "uid" && (strings.Contains(key, "[REDACTED_") || strings.Contains(key, "[地址")) {
			return nil, errArguments
		}
		if strings.HasPrefix(key, "omni-"+kind+"-") {
			value := rt.WorkspaceReads.load(rt.Session, r.ID, key)
			if value == "" {
				return nil, errArguments
			}
			if kind == "threadId" {
				// 往来代号指向原信。即使邮件 ID 恰好形如 M1，也不能再次解析成资料编号。
				threadAnchor = slices.ContainsFunc(r.Progress.Sources, func(src agentharness.OmniSource) bool { return src.Kind == "mail" && src.ID == value })
				if !threadAnchor {
					return nil, errArguments
				}
			}
			args[field] = value
		}
	}
	if query, ok := args["query"].(string); ok {
		resolved, err := rt.localQuery(r, query)
		if err != nil {
			return nil, err
		}
		if c.Name == "search_mailbox" {
			resolved, err = mailboxKeywords(resolved)
			if err != nil {
				return nil, err
			}
		}
		args["query"] = resolved
	}
	if c.Name == "search_mailbox" {
		if subject, ok := args["subject"].(string); ok {
			value, err := rt.localQuery(r, subject)
			if err != nil {
				return nil, err
			}
			args["subject"] = value
		}
		terms, _ := args["keywords"].([]any)
		for i, term := range terms {
			word, _ := term.(string)
			resolved, err := rt.localQuery(r, word)
			if err != nil {
				return nil, err
			}
			terms[i] = resolved
		}
	}
	for _, key := range []string{"to", "cc", "bcc", "email", "peerEmail", "primaryEmail", "alternateEmails", "peerKey", "sender"} {
		switch value := args[key].(type) {
		case string:
			v, err := rt.localAddress(r, value)
			if err != nil {
				return nil, err
			}
			args[key] = v
		case []any:
			for i, item := range value {
				if addr, ok := item.(string); ok {
					v, err := rt.localAddress(r, addr)
					if err != nil {
						return nil, err
					}
					value[i] = v
				}
			}
		}
	}
	mailFields := []string{"mailId", "replyToMailId"}
	if c.Name == "read_thread" && !threadAnchor {
		mailFields = append(mailFields, "id")
	}
	for _, key := range mailFields {
		if ref, ok := args[key].(string); ok {
			if mailID, found := r.resolveMailRef(ref); found {
				args[key] = mailID
			}
		}
	}
	if ids, ok := args["mailIds"].([]any); ok {
		for i, id := range ids {
			ref, _ := id.(string)
			if mailID, found := r.resolveMailRef(ref); found {
				ids[i] = mailID
			}
		}
	}
	return json.Marshal(args)
}

func isContactRead(args json.RawMessage) bool {
	var in struct{ Resource string }
	return json.Unmarshal(args, &in) == nil && (in.Resource == "contacts" || in.Resource == "enterprise_contacts")
}
