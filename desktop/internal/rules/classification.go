package rules

import (
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/conditions"
	"omnimail/internal/mailfolders"
)

func checkMoveRule(db mailfolders.Queryer, rule InboxRuleDTO, incremental bool) error {
	if len(rule.Conditions) == 0 {
		return apperr.New(apperr.CodeInvalidInput, "请设置至少一条匹配条件")
	}
	if err := conditions.Validate(rule.Conditions, rule.MatchMode, true); err != nil {
		return err
	}
	if err := validateActions(db, rule); err != nil {
		return err
	}
	for _, a := range rule.Actions {
		if !strings.EqualFold(a.Type, "move") || mailfolders.IsStandardTarget(a.Target) {
			continue
		}
		if !incremental {
			return apperr.New(apperr.CodeInvalidInput, "历史补齐跳过云端归类")
		}
		if err := mailfolders.CheckTarget(db, rule.AccountScope, a.Target); err != nil {
			return err
		}
	}
	return nil
}

func validateActions(db mailfolders.Queryer, r InboxRuleDTO) error {
	if len(r.Actions) > 12 {
		return apperr.New(apperr.CodeInvalidInput, "每条收件规则最多设置 12 项操作")
	}
	for _, a := range r.Actions {
		switch strings.ToLower(a.Type) {
		case "record":
			if len(r.Actions) != 1 || a.Target != "" {
				return apperr.New(apperr.CodeInvalidInput, "仅记录命中时请移除其他规则操作")
			}
		case "archive", "delete", "trash", "mark_spam", "spam", "mark_read", "read", "star":
		case "move":
			if a.Target == "" {
				return apperr.New(apperr.CodeInvalidInput, "请选择目标文件夹")
			}
		case "add_label", "label":
			var ok bool
			if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM labels WHERE id=?)`, a.Target).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return apperr.New(apperr.CodeInvalidInput, "目标标签不可用，请重新选择")
			}
		default:
			return apperr.New(apperr.CodeInvalidInput, "请选择可用的收件规则操作")
		}
	}
	return nil
}
