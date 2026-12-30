package mcpserver

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/documentread"
	"omnimail/internal/omniagent"
	"omnimail/internal/search"
)

// 相同往来编号可能出现在不同邮箱。确认卡与实际读取都绑定本次定位到的原信。
func omniThreadArgs(g *GuardContext, call omniagent.WorkspaceCall) (json.RawMessage, error) {
	var in struct {
		ID string `json:"id"`
		readPageInput
	}
	if json.Unmarshal(call.Args, &in) != nil || in.ID == "" || !validInputText(in.ID, 128) {
		return nil, omniagent.ErrScope
	}
	accounts, err := readableAccountIDs(g)
	if err != nil {
		return nil, err
	}
	mailID, _, err := search.ScopedThreadAnchor(g.Session.DB, in.ID, accounts)
	if err != nil {
		return nil, err
	}
	in.ID = mailID
	if in.PageSize == 0 {
		in.PageSize = omniThreadPage
	}
	if in.PageSize < 1 || in.PageSize > omniThreadPage {
		return nil, omniagent.ErrScope
	}
	return json.Marshal(in)
}

func pinOmniMail(g *GuardContext, s config.AppSettings, result *omniagent.WorkspaceResult, id string, ordered bool) bool {
	if id == "" {
		return false
	}
	mail, err := ai.InspectAgentMail(g.context(), g.Session.DB, s, id, false)
	if err != nil || mail.Sensitive {
		return false
	}
	source := omniagent.Source{Kind: "mail", ID: id, Account: mail.Account, Version: mail.Version}
	if ordered {
		source.MatchTime = mail.ReceivedAt
		source.MatchFolder = mail.Folder
	}
	result.Sources = append(result.Sources, source)
	return true
}

// 搜索、往来和聊天记录只复用存储层返回的定位信息。每封正文统一走 AI 共享投影。
func projectOmniMail(g *GuardContext, s config.AppSettings, call omniagent.WorkspaceCall, obj map[string]any, result *omniagent.WorkspaceResult) (map[string]any, error) {
	ctx := g.context()
	if call.Name == "get_message" {
		id := strField(obj, "id")
		if !pinOmniMail(g, s, result, id, false) {
			return nil, omniagent.ErrScope
		}
		body, err := ai.AgentMailText(ctx, g.Session.DB, s, id, false)
		if err != nil {
			return nil, err
		}
		var req documentread.PageRequest
		if json.Unmarshal(call.Args, &req) != nil {
			return nil, omniagent.ErrScope
		}
		if req.Limit == 0 || req.Limit > omniTextPage {
			req.Limit = omniTextPage
		}
		page, err := documentread.TextPage(ctx, body, req)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(page.Text) != "" {
			result.ReadMailIDs = append(result.ReadMailIDs, id)
		}
		attachments, _ := obj["attachments"].([]any)
		listed := attachments[:min(len(attachments), omniMailPage)]
		ids := make([]string, 0, len(listed))
		for _, item := range listed {
			attachment, _ := item.(map[string]any)
			attachmentID := strField(attachment, "id")
			if call.Reference != nil {
				attachmentID = call.Reference("attachmentId", attachmentID)
			}
			ids = append(ids, attachmentID)
		}
		if call.Reference != nil {
			obj["threadId"] = call.Reference("threadId", id)
		}
		return map[string]any{
			"id": id, "accountId": obj["accountId"], "threadId": obj["threadId"],
			"bodyText": page.Text, "offset": page.Offset, "nextOffset": page.NextOffset, "hasMore": page.HasMore,
			"attachmentIds": ids, "attachmentCount": len(attachments), "unread": obj["unread"], "starred": obj["starred"],
		}, nil
	}
	key := "items"
	if call.Name == "get_thread" || call.Name == "get_conversation" {
		key = "messages"
	}
	rows, _ := obj[key].([]any)
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item, _ := row.(map[string]any)
		id := strField(item, "id")
		if call.Name == "get_conversation" && strField(item, "mailId") != "" {
			id = strField(item, "mailId")
		}
		if call.Name == "list_conversations" {
			id = strField(item, "latestMailId")
		}
		if !pinOmniMail(g, s, result, id, call.Name == "search_messages" || call.Name == "get_thread") {
			continue
		}
		excerpt, err := ai.AgentMailExcerpt(ctx, g.Session.DB, s, id, "")
		if err != nil {
			return nil, err
		}
		snippet := truncatePreviewRunes(excerpt, 320)
		if strings.TrimSpace(snippet) != "" {
			result.ReadMailIDs = append(result.ReadMailIDs, id)
		}
		mail := map[string]any{"id": id, "accountId": result.Sources[len(result.Sources)-1].Account, "snippet": snippet}
		for _, field := range []string{"threadId", "peerKey", "unread", "starred", "hasAttachment"} {
			if value, ok := item[field]; ok {
				mail[field] = value
			}
		}
		if thread := strField(mail, "threadId"); thread != "" && call.Reference != nil {
			mail["threadId"] = call.Reference("threadId", id)
		}
		if call.Name == "list_conversations" && call.Reference != nil {
			mail["peerKey"] = call.Reference("peerKey", strField(item, "peerKey"))
		}
		items = append(items, mail)
	}
	out := map[string]any{key: items}
	for _, field := range []string{"nextCursor", "hasMore", "nextBeforeCursor", "hasMoreOlder"} {
		if value, ok := obj[field]; ok {
			out[field] = value
		}
	}
	if (call.Name == "list_conversations" || call.Name == "search_messages" || call.Name == "get_thread") && call.Reference != nil {
		out["nextCursor"] = call.Reference("cursor", strField(obj, "nextCursor"))
	}
	if call.Name == "search_messages" {
		mailboxCoverage(out, len(items), s.AiIncludeSenderAndAttachments)
	}
	return out, ctx.Err()
}

// 沿用正文视图的同邮箱去重与排序。游标绑定有序集合，换邮箱或成员发生变化时要求重新定位。
func omniThreadPageResult(detail search.MailItemDTO, raw json.RawMessage) (toolOutcome, error) {
	var input readPageInput
	if json.Unmarshal(raw, &input) != nil || input.PageSize < 1 || input.PageSize > omniThreadPage {
		return toolOutcome{}, omniagent.ErrScope
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "%q/%q", detail.AccountID, detail.ThreadID)
	for _, item := range detail.Messages {
		fmt.Fprintf(hash, "/%q", item.ID)
	}
	key := fmt.Sprintf("thread/%x", hash.Sum(nil))
	after, size, err := input.resolve(key)
	if err != nil || after > int64(len(detail.Messages)) {
		return toolOutcome{}, omniagent.ErrScope
	}
	end := min(int(after)+size, len(detail.Messages))
	rows := make([]map[string]string, 0, size)
	for _, item := range detail.Messages[after:end] {
		rows = append(rows, map[string]string{"id": item.ID})
	}
	data := map[string]any{"messages": rows, "hasMore": end < len(detail.Messages)}
	if end < len(detail.Messages) {
		data["nextCursor"] = encodeReadCursor(key, int64(end))
	}
	return toolOutcome{Data: data, Summary: "分页读取邮件往来"}, nil
}
