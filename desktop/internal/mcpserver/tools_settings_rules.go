package mcpserver

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/rules"
	"omnimail/internal/search"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

var allowedRuleActions = map[string]bool{
	"move": true, "archive": true, "mark_read": true, "star": true,
	"add_label": true, "trash": true, "mark_spam": true, "record": true,
}

func (m *Manager) toolUpsertInboxRule(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ID           string                `json:"id"`
		Name         string                `json:"name"`
		Enabled      *bool                 `json:"enabled"`
		Priority     int                   `json:"priority"`
		MatchMode    string                `json:"matchMode"`
		AccountScope string                `json:"accountScope"`
		Conditions   []rules.RuleCondition `json:"conditions"`
		Actions      []rules.RuleAction    `json:"actions"`
		StopMatching bool                  `json:"stopMatching"`
		DryRun       bool                  `json:"dryRun"`
	}
	if err := decodeStrictJSON(raw, &in, "收件规则参数无效"); err != nil {
		return toolOutcome{}, err
	}
	if !validInputText(in.ID, 128) || !validInputText(in.Name, 120) || strings.TrimSpace(in.Name) == "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供 1 至 120 字符的规则名称")
	}
	matchMode := strings.ToUpper(strings.TrimSpace(in.MatchMode))
	if matchMode == "" {
		matchMode = "AND"
	}
	if matchMode != "AND" && matchMode != "OR" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "matchMode 仅支持 AND 或 OR")
	}
	scope := strings.TrimSpace(in.AccountScope)
	if scope == "" {
		scope = "all"
	}
	if scope != "all" {
		_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
		if err != nil {
			return toolOutcome{}, err
		}
		if _, ok := allowedMap[scope]; !ok {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "accountScope 须为 all 或当前工作空间内有效的常规邮箱 ID")
		}
	}
	if len(in.Conditions) == 0 || len(in.Actions) == 0 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "conditions 与 actions 均不能为空")
	}
	for i := range in.Actions {
		actType := strings.ToLower(strings.TrimSpace(in.Actions[i].Type))
		target := strings.TrimSpace(in.Actions[i].Target)
		if !allowedRuleActions[actType] {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "不支持的规则动作类型："+actType+"（仅支持 move/archive/mark_read/star/add_label/trash/mark_spam/record）")
		}
		if actType == "move" && !mailfolders.IsStandardTarget(target) && !mailfolders.IsCustom(target) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "move 动作的 target 须为 inbox/archive/trash/spam 或真实 imap:... 目录标识")
		}
		if actType == "add_label" {
			var cnt int
			if target == "" || gctx.Session.DB.QueryRow(`SELECT COUNT(1) FROM labels WHERE id = ?`, target).Scan(&cnt) != nil || cnt == 0 {
				return toolOutcome{}, apperr.New(apperr.CodeNotFound, "add_label 动作的 target 标签 ID 不存在："+target)
			}
		}
		in.Actions[i] = rules.RuleAction{Type: actType, Target: target}
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	dto := rules.InboxRuleDTO{
		ID: strings.TrimSpace(in.ID), Name: strings.TrimSpace(in.Name), Enabled: enabled,
		Priority: in.Priority, MatchMode: matchMode, AccountScope: scope,
		Conditions: in.Conditions, Actions: in.Actions, StopMatching: in.StopMatching,
	}
	if in.DryRun {
		preview, err := rules.PreviewRule(gctx.Session.DB, dto)
		if err != nil {
			return toolOutcome{}, err
		}
		return toolOutcome{
			Data:    map[string]any{"dryRun": true, "hitCount": preview.HitCount, "samples": preview.Samples},
			Summary: fmt.Sprintf("预览收件规则 · 命中 %d 封", preview.HitCount),
		}, nil
	}
	saved, err := rules.SaveRule(gctx.Session.DB, dto)
	if err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{
		Data:    map[string]any{"dryRun": false, "rule": saved},
		Summary: "保存收件规则 · " + truncatePreviewRunes(saved.Name, 48),
	}, nil
}

func (m *Manager) toolUpsertLabel(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := decodeStrictJSON(raw, &in, "邮件标签参数无效"); err != nil {
		return toolOutcome{}, err
	}
	if !validInputText(in.ID, 128) || !validInputText(in.Name, 120) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "标签参数无效")
	}
	color := strings.TrimSpace(in.Color)
	if color != "" && !hexColorPattern.MatchString(color) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "color 须为 6 位十六进制颜色，例如 #2563EB")
	}
	saved, err := search.SaveLabel(gctx.Session.DB, search.MailLabelDTO{ID: strings.TrimSpace(in.ID), Name: strings.TrimSpace(in.Name), Color: color})
	if err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{Data: map[string]any{"label": saved}, Summary: "保存邮件标签 · " + saved.Name}, nil
}

func (m *Manager) toolUpsertContact(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ID              string   `json:"id"`
		Name            string   `json:"name"`
		Email           string   `json:"email"`
		Company         string   `json:"company"`
		Title           string   `json:"title"`
		Phone           string   `json:"phone"`
		Note            string   `json:"note"`
		SourceAccountID string   `json:"sourceAccountId"`
		Groups          []string `json:"groups"`
		VIP             bool     `json:"vip"`
	}
	if err := decodeStrictJSON(raw, &in, "联系人参数无效"); err != nil {
		return toolOutcome{}, err
	}
	for _, f := range []struct {
		v   string
		max int
	}{{in.ID, 128}, {in.Name, 160}, {in.Email, 256}, {in.Company, 160}, {in.Title, 160}, {in.Phone, 64}, {in.Note, 2000}, {in.SourceAccountID, 128}} {
		if !validInputText(f.v, f.max) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "联系人字段超出长度或包含无效字符")
		}
	}
	if accID := strings.TrimSpace(in.SourceAccountID); accID != "" {
		_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
		if err != nil {
			return toolOutcome{}, err
		}
		if _, ok := allowedMap[accID]; !ok {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "sourceAccountId 不属于当前工作空间的有效邮箱")
		}
	}
	cleanGroups := make([]string, 0, len(in.Groups))
	for _, g := range in.Groups {
		trimmed := strings.TrimSpace(g)
		if trimmed != "" && validInputText(trimmed, 64) {
			cleanGroups = append(cleanGroups, trimmed)
		}
	}
	saved, err := contacts.SaveContact(gctx.Session.DB, contacts.ContactItemDTO{
		ID: strings.TrimSpace(in.ID), Name: strings.TrimSpace(in.Name), Email: strings.TrimSpace(in.Email),
		Company: strings.TrimSpace(in.Company), Title: strings.TrimSpace(in.Title),
		Phone: strings.TrimSpace(in.Phone), Note: strings.TrimSpace(in.Note),
		SourceAccountID: strings.TrimSpace(in.SourceAccountID), Groups: cleanGroups, VIP: in.VIP,
	})
	if err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{Data: map[string]any{"contact": saved}, Summary: "保存联系人 · " + truncatePreviewRunes(saved.Name, 48)}, nil
}
