package rules

import (
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"strings"
)

func checkMoveRule(db mailfolders.Queryer, rule InboxRuleDTO, incremental bool) error {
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
		if len(rule.Conditions) == 0 || len(rule.Conditions) > 32 {
			return apperr.New(apperr.CodeInvalidInput, "请设置有效的归类条件")
		}
		for _, c := range rule.Conditions {
			val := strings.TrimSpace(c.Value)
			if c.Field == "has_attachment" {
				continue
			}
			if val == "" || len(val) > 1024 {
				return apperr.New(apperr.CodeInvalidInput, "请填写有效的归类条件")
			}
			switch c.Field {
			case "sender_email":
				user, domain, ok := strings.Cut(val, "@")
				if !ok || user == "" || domain == "" || strings.Contains(domain, "@") || strings.ContainsAny(val, " \t\r\n") {
					return apperr.New(apperr.CodeInvalidInput, "请输入完整的发件人邮箱地址")
				}
			case "sender_domain":
				domain := strings.TrimPrefix(val, "@")
				if domain == "" || strings.ContainsAny(domain, "@ /\t\r\n") {
					return apperr.New(apperr.CodeInvalidInput, "请输入有效的发件人域名")
				}
			case "sender", "from", "subject", "body", "attachment_ext", "recipient", "to":
			default:
				return apperr.New(apperr.CodeInvalidInput, "请选择有效的归类条件")
			}
		}
	}
	return nil
}
