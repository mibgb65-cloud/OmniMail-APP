package mcpserver

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
)

// 本机业务工具可向桌面返回完整对象。给外部模型的只是一页文本、定位标识或操作回执。
func omniToolResult(g *GuardContext, s config.AppSettings, call omniagent.WorkspaceCall, data any) (omniagent.WorkspaceResult, error) {
	if page, ok := data.(omniSubjectPage); ok {
		return page.project(g, s, call)
	}
	result := omniagent.WorkspaceResult{DraftVersions: g.omniDraftVersions}
	if material, ok := data.(materialResult); ok {
		if material.Data["kind"] != "text" {
			return result, omniagent.ErrScope
		}
		result.File = omniMaterialSource(call.Name, material.Data)
		data = material.Data
	}
	if draft, ok := data.(outbox.ComposeDraftState); ok {
		version := outbox.DraftVersion(draft)
		result.DraftVersions = map[string]string{draft.ID: version}
		if call.Name != "get_draft" {
			data = map[string]any{"draftId": draft.ID, "accountId": draft.AccountID, "status": "saved"}
		} else if g.omniDraft == nil || version != g.omniDraft.version {
			return result, omniagent.ErrScope
		}
	}
	if call.Name == "ui_open_compose_prefill" {
		obj, _ := data.(map[string]any)
		if draft, ok := obj["draft"].(outbox.ComposeDraftState); ok {
			result.DraftVersions = map[string]string{draft.ID: outbox.DraftVersion(draft)}
			data = map[string]any{"draftId": draft.ID, "accountId": draft.AccountID, "opened": true}
		}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return result, err
	}
	var obj map[string]any
	if err = json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return result, omniagent.ErrScope
	}
	switch call.Name {
	case "get_workspace_context":
		// 当前视图仅需要定位标识，正文单独授权。
		delete(obj, "selectedMailSubject")
		delete(obj, "selectedMailSender")
		if call.Reference != nil {
			omniWorkspaceRefs(obj, call.Reference)
		}
	case "get_message", "search_messages", "get_thread", "get_conversation", "list_conversations":
		obj, err = projectOmniMail(g, s, call, obj, &result)
		if err != nil {
			return result, err
		}
	case "read_attachment":
		if !pinOmniMail(g, s, &result, strField(obj, "mailId"), false) {
			return result, omniagent.ErrScope
		}
	case "read_business_data", "list_attachments", "list_calendar_events":
		filterOmniRows(g, s, &result, obj, call)
	case "upsert_calendar_event", "set_calendar_completed":
		if call.Reference != nil {
			obj["uid"] = call.Reference("uid", strField(obj, "uid"))
		}
	case "ui_open_compose_prefill":
		delete(obj, "draft")
	case "upsert_contact":
		contact, _ := obj["contact"].(map[string]any)
		obj = map[string]any{"id": contact["id"], "status": "saved"}
	case "configure_smart_filing":
		delete(obj, "examples")
	case "update_business_preferences":
		delete(obj, "preferences")
	case "upsert_inbox_rule":
		delete(obj, "samples")
		if rule, ok := obj["rule"].(map[string]any); ok {
			obj["id"] = rule["id"]
			delete(obj, "rule")
		}
	case "read_linked_mailbox":
		filterLinkedMail(obj, s)
	}
	if id := strField(obj, "attachmentId"); id != "" && call.Reference != nil {
		obj["attachmentId"] = call.Reference("attachmentId", id)
	}
	share := call.ShareText
	if share == nil {
		share = ai.RedactOutgoingPrompt
	}
	// 先逐字段脱敏，再序列化。正文内的引号和换行不能破坏续读位置及回执结构。
	cleanOmniFields(obj, share)
	raw, err = json.Marshal(obj)
	if len(raw) > 24<<10 {
		// 正文分页至多 2500 字，即使所有字符都需 JSON 转义也能完整保留。
		if call.ReadOnly {
			return result, apperr.New(apperr.CodeInvalidInput, "结果较长，请缩小范围、按单项读取或减小每页条数")
		}
		raw, err = json.Marshal(map[string]any{"status": "completed", "detailsOmitted": true, "previewOnly": obj["previewOnly"], "dryRun": obj["dryRun"]})
	}
	result.Text = string(raw)
	return result, err
}

func strField(obj map[string]any, key string) string {
	value, _ := obj[key].(string)
	return value
}

func cleanOmniFields(value any, share func(string) string) any {
	switch v := value.(type) {
	case string:
		return share(v)
	case []string:
		for i, item := range v {
			v[i] = share(item)
		}
	case []map[string]any:
		for _, item := range v {
			cleanOmniFields(item, share)
		}
	case []any:
		for i, item := range v {
			v[i] = cleanOmniFields(item, share)
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			item := v[key]
			if strings.EqualFold(key, "attachmentsJson") {
				delete(v, key)
				continue
			}
			switch strings.TrimSuffix(strings.ToLower(key), "json") {
			case "rawheaders", "headers", "otp", "bodyhtml", "sanitizedhtml", "html", "filepath", "fileurl", "knowledgedir",
				"base64", "filebase64", "dataurl", "envelope", "chatturns", "insight", "tooltraces", "segments",
				"remotesessionid", "password", "token", "apikey", "accesstoken", "refreshtoken", "secret":
				delete(v, key)
			default:
				v[key] = cleanOmniFields(item, share)
			}
		}
	}
	return value
}

func filterLinkedMail(value any, s config.AppSettings) {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			filterLinkedMail(item, s)
		}
	case map[string]any:
		body := firstNonEmpty(strField(v, "bodyText"), strField(v, "plainText"), strField(v, "body"))
		if ai.ClassifySensitiveMail(strField(v, "folder"), strField(v, "subject"), body, strField(v, "snippet"), "", "", false).Tier != ai.SensitiveNone {
			clear(v)
			v["blocked"] = true
			return
		}
		for key, item := range v {
			switch strings.ToLower(key) {
			case "subject":
				if !s.AiIncludeSenderAndAttachments {
					delete(v, key)
				}
			case "sendername", "fromname", "lastfromname":
				if !s.AiIncludeSenderName {
					delete(v, key)
				}
			case "sender", "senderemail", "from", "lastfrom", "to", "cc", "bcc", "recipients":
				delete(v, key)
			default:
				filterLinkedMail(item, s)
			}
		}
	}
}
