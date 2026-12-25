package omniagent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

func (r *Run) addressPrompt() string {
	prompt := r.Prompt
	for i, addr := range ai.AgentAddresses(r.Prompt) {
		prompt = strings.Replace(prompt, addr, fmt.Sprintf("[地址%d]", i+1), 1)
	}
	return ai.RedactOutgoingPrompt(prompt)
}

// 补充回答和通讯录地址仅在本机当前解锁周期可还原。任务检查点只保存摘要。
func (rt Runtime) addressText(r *Run, text string) string {
	initial := ai.AgentAddresses(r.Prompt)
	for _, addr := range ai.AgentAddresses(text) {
		index := slices.Index(initial, addr)
		if index < 0 {
			hash := digest(addr)
			pos := slices.Index(r.AddressHashes, hash)
			if pos < 0 {
				pos = len(r.AddressHashes)
				r.AddressHashes = append(r.AddressHashes, hash)
			}
			rt.WorkspaceReads.put(rt.Session, r.ID, addr)
			index = len(initial) + pos
		}
		text = strings.Replace(text, addr, fmt.Sprintf("[地址%d]", index+1), 1)
	}
	return ai.RedactOutgoingPrompt(text)
}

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
			if mail, found := r.mailByRef(ref); found {
				args[key] = mail.ID
			}
		}
	}
	if ids, ok := args["mailIds"].([]any); ok {
		for i, id := range ids {
			ref, _ := id.(string)
			if mail, found := r.mailByRef(ref); found {
				ids[i] = mail.ID
			}
		}
	}
	return json.Marshal(args)
}

func isContactRead(args json.RawMessage) bool {
	var in struct{ Resource string }
	return json.Unmarshal(args, &in) == nil && (in.Resource == "contacts" || in.Resource == "enterprise_contacts")
}

var addressToken = regexp.MustCompile(`\[地址[1-9][0-9]*\]`)

func (rt Runtime) localAddress(r *Run, value string) (string, error) {
	if !strings.Contains(value, "[地址") && !strings.Contains(value, "[REDACTED_") {
		return value, nil
	}
	addresses := ai.AgentAddresses(r.Prompt)
	for i, addr := range addresses {
		if value == fmt.Sprintf("[地址%d]", i+1) {
			return addr, nil
		}
	}
	for i, hash := range r.AddressHashes {
		if value == fmt.Sprintf("[地址%d]", len(addresses)+i+1) {
			if addr := rt.WorkspaceReads.load(rt.Session, r.ID, hash); addr != "" {
				return addr, nil
			}
			break
		}
	}
	return "", errArguments
}

// 保留模型原有的代号用于协议续接和节选核验。实际检索条件仅在本机展开。
func (rt Runtime) localQuery(r *Run, query string) (string, error) {
	for _, key := range addressToken.FindAllString(query, -1) {
		addr, err := rt.localAddress(r, key)
		if err != nil {
			return "", err
		}
		query = strings.Replace(query, key, addr, 1)
	}
	if strings.Contains(query, "[地址") || strings.Contains(query, "[REDACTED_EMAIL]") {
		return "", errArguments
	}
	return query, nil
}
