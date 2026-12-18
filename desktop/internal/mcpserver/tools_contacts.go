package mcpserver

import (
	"encoding/json"

	"omnimail/internal/apperr"
)

func (m *Manager) toolSearchContacts(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		readPageInput
		Query, Keyword string
	}
	if (len(raw) > 0 && json.Unmarshal(raw, &input) != nil) || !validInputText(input.Query, 256) || !validInputText(input.Keyword, 256) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的通讯录检索参数")
	}
	if input.PageSize == 0 {
		input.PageSize = 30
	}
	params, _ := json.Marshal(map[string]any{"resource": "contacts", "query": firstNonEmpty(input.Query, input.Keyword), "cursor": input.Cursor, "pageSize": input.PageSize})
	outcome, err := m.toolReadBusinessData(gctx, params)
	if err != nil {
		return outcome, err
	}
	data := outcome.Data.(map[string]any)
	items := data["items"].([]map[string]any)
	if !internalAgentRead(gctx) && !clientHasScope(gctx.Client, ScopeReadBusiness) {
		for i, item := range items {
			items[i] = map[string]any{"id": item["id"], "name": item["name"], "email": item["email"], "alternateEmails": item["alternateEmails"], "company": item["company"], "title": item["title"]}
		}
	}
	data["contacts"] = items
	delete(data, "items")
	return outcome, nil
}
