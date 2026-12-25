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
	for _, source := range visibleBusinessSources(gctx) {
		if !canReadSource(gctx, source) {
			continue
		}
		resources = append(resources, map[string]any{"resource": source.Name, "description": source.Description, "tool": "read_business_data", "supportsSearch": source.Search != "", "supportsAccount": source.Account != ""})
	}
	if canReadSource(gctx, businessSource{Name: "enterprise_contacts"}) {
		resources = append(resources, map[string]any{"resource": "enterprise_contacts", "description": "已同步的 263 企业通讯录成员（按邮箱、姓名、部门或拼音检索）", "tool": "read_business_data", "supportsSearch": true, "supportsAccount": true})
	}
	resources = append(resources, map[string]any{"resource": "preferences", "description": "常用设置、默认发件邮箱、AI/翻译/验证码开关及自动回复", "tool": "read_business_data", "supportsSearch": false, "supportsAccount": false})
	routes := m.toolRoutes()
	for _, entry := range []struct{ name, description, tool string }{
		{"mail", "全部邮件正文、邮件头和往来", "search_messages / get_thread / get_message"},
		{"attachments", "邮件附件、内嵌图片及原文件", "list_attachments / read_attachment"},
		{"knowledge", "本地资料库中的文件与文件夹", "list_knowledge_files / read_knowledge_file"},
		{"conversations", "联系人对话和多人讨论往来", "list_conversations / get_conversation"},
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
	return toolOutcome{Data: map[string]any{"resources": resources, "fullWorkspaceRead": internalAgentRead(gctx)}, Summary: fmt.Sprintf("查看邮箱数据列表 · %d 类", len(resources))}, nil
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
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "数据查询参数无效")
	}
	if input.Resource == "preferences" {
		settings := config.LoadProfileSettings(gctx.Session.ProfileDir)
		return toolOutcome{Data: workspacePreferencesSnapshot(settings), Summary: "读取常用设置"}, nil
	}
	if input.Resource == "enterprise_contacts" {
		return readEnterpriseContactsPage(gctx, input.AccountID, input.ID, input.Query, input.readPageInput)
	}
	var source *businessSource
	for _, item := range visibleBusinessSources(gctx) {
		if item.Name == input.Resource {
			source = &item
			break
		}
	}
	if source == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "未知业务资源，请先调用 list_business_resources")
	}
	if !canReadSource(gctx, *source) {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "当前连接缺少读取此数据的权限")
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
