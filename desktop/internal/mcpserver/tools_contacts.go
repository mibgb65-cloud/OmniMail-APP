package mcpserver

import (
	"encoding/json"
	"fmt"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
)

func (m *Manager) toolSearchContacts(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct{ Query, Keyword string }
	if (len(raw) > 0 && json.Unmarshal(raw, &in) != nil) || !validInputText(in.Query, 256) || !validInputText(in.Keyword, 256) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的通讯录检索参数")
	}
	kw := firstNonEmpty(in.Query, in.Keyword)
	all, err := contacts.ListContacts(gctx.Session.DB, contacts.ContactQuery{Keyword: kw})
	if err != nil {
		return toolOutcome{}, err
	}
	if len(all) > 30 {
		all = all[:30]
	}
	items := make([]map[string]any, 0, len(all))
	for _, c := range all {
		items = append(items, map[string]any{
			"id": c.ID, "name": c.Name, "email": c.Email, "alternateEmails": c.AlternateEmails, "company": c.Company, "title": c.Title,
		})
	}
	return toolOutcome{Data: map[string]any{"contacts": items}, Summary: fmt.Sprintf("检索通讯录 · 返回 %d 条", len(items))}, nil
}
