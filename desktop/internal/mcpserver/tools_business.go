package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func (m *Manager) toolListBusinessResources(gctx *GuardContext, _ json.RawMessage) (toolOutcome, error) {
	resources := []map[string]any{}
	for _, source := range businessSources() {
		if !canReadSource(gctx, source) {
			continue
		}
		resources = append(resources, map[string]any{"resource": source.Name, "description": source.Description, "tool": "read_business_data", "supportsSearch": source.Search != "", "supportsAccount": source.Account != ""})
	}
	resources = append(resources, map[string]any{"resource": "preferences", "description": "工作台业务偏好、默认发件身份及休假自动回复", "tool": "read_business_data"})
	routes := m.toolRoutes()
	for _, entry := range []struct{ name, description, tool string }{
		{"mail", "全部邮件正文、邮件头和往来", "search_messages / get_thread / get_message"},
		{"attachments", "邮件附件、内联图片及原文件", "list_attachments / read_attachment"},
		{"knowledge", "绑定知识库中的文件与目录", "list_knowledge_files / read_knowledge_file"},
		{"conversations", "联系人对话和群聊往来", "list_conversations / get_conversation"},
		{"linked_mailboxes", "WorkBuddy 与 Muse 接入邮箱业务", "read_linked_mailbox"},
	} {
		var available []string
		for _, name := range strings.Split(entry.tool, " / ") {
			if route, ok := routes[name]; ok && canCallRoute(gctx.Client, route) {
				available = append(available, name)
			}
		}
		if len(available) > 0 {
			resources = append(resources, map[string]any{"resource": entry.name, "description": entry.description, "tool": strings.Join(available, " / ")})
		}
	}
	return toolOutcome{Data: map[string]any{"resources": resources, "fullWorkspaceRead": internalAgentRead(gctx)}, Summary: fmt.Sprintf("查看业务读取目录 · %d 类", len(resources))}, nil
}

func (m *Manager) toolReadBusinessData(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		readPageInput
		Resource  string `json:"resource"`
		AccountID string `json:"accountId"`
		ID        string `json:"id"`
		Query     string `json:"query"`
	}
	if json.Unmarshal(raw, &input) != nil || !validInputText(input.Resource, 64) || !validInputText(input.AccountID, 128) || !validInputText(input.ID, 4096) || !validInputText(input.Query, 1024) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "业务查询参数无效")
	}
	if input.Resource == "preferences" {
		settings := config.LoadProfileSettings(gctx.Session.ProfileDir)
		return toolOutcome{Data: map[string]any{
			"language": settings.Language, "threadOrder": settings.ThreadOrder, "defaultSendAccountId": settings.DefaultSendAccountID,
			"lockReplyToOriginalAccount": settings.LockReplyToOriginalAccount, "undoSendSeconds": settings.UndoSendSeconds,
			"autoAppendSignature": settings.AutoAppendSignature, "autoReply": settings.AutoReply,
			"syncIntervalMinutes": settings.SyncIntervalMinutes, "offlineRetentionDays": settings.OfflineRetentionDays,
			"calendarReminders": settings.CalendarReminders,
		}, Summary: "读取工作台业务偏好"}, nil
	}
	var source *businessSource
	for _, item := range businessSources() {
		if item.Name == input.Resource {
			source = &item
			break
		}
	}
	if source == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "未知业务资源，请先调用 list_business_resources")
	}
	if !canReadSource(gctx, *source) {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "当前连接缺少此业务资料所需的读取权限")
	}
	where, args := []string{firstNonEmpty(source.Where, "1=1")}, []any{}
	if source.Account != "" {
		_, allowed, err := resolveReadableAccounts(gctx)
		if err != nil {
			return toolOutcome{}, err
		}
		var ids []any
		for id := range allowed {
			ids = append(ids, id)
		}
		if input.AccountID != "" {
			if _, ok := allowed[input.AccountID]; !ok {
				return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "该邮箱未授权读取")
			}
			ids = []any{input.AccountID}
		}
		if len(ids) == 0 {
			where = append(where, "0=1")
		} else {
			where = append(where, source.Account+" IN ("+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+")")
			args = append(args, ids...)
		}
	} else if input.AccountID != "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "此业务资源属于整个工作空间，请省略 accountId")
	}
	if input.ID != "" {
		where = append(where, source.ID+"=?")
		args = append(args, input.ID)
	}
	if input.Query != "" {
		if source.Search == "" {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "此资源使用 ID 或分页读取，请省略 query")
		}
		where = append(where, "("+source.Search+") LIKE ? ESCAPE '\\'")
		args = append(args, "%"+escapeLike(input.Query)+"%")
	}
	data, err := readRowsPage(gctx.context(), gctx.Session.DB, input.Resource, source.From, source.Fields, strings.Join(where, " AND "), args, input.readPageInput)
	if err != nil {
		return toolOutcome{}, err
	}
	data["resource"] = source.Name
	return toolOutcome{Data: data, Summary: fmt.Sprintf("读取%s · %v 项", source.Description, data["count"])}, nil
}
