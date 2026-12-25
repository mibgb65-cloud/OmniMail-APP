package rules

import (
	"fmt"
	"strings"

	"omnimail/internal/conditions"
)

type RuleCondition = conditions.Condition

type RuleAction struct {
	Type   string `json:"type"`
	Target string `json:"target"`
}

type InboxRuleDTO struct {
	ID                string          `json:"id"`
	Name              string          `json:"name"`
	Enabled           bool            `json:"enabled"`
	Priority          int             `json:"priority"`
	MatchMode         string          `json:"matchMode"`
	AccountScope      string          `json:"accountScope"`
	ConditionSummary  string          `json:"conditionSummary"`
	ActionSummary     string          `json:"actionSummary"`
	ConditionField    string          `json:"conditionField"`
	ConditionOperator string          `json:"conditionOperator"`
	ConditionValue    string          `json:"conditionValue"`
	AttachmentExt     string          `json:"attachmentExt,omitempty"`
	ActionType        string          `json:"actionType"`
	ActionTarget      string          `json:"actionTarget"`
	Conditions        []RuleCondition `json:"conditions,omitempty"`
	Actions           []RuleAction    `json:"actions,omitempty"`
	StopMatching      bool            `json:"stopMatching"`
	HitsLast7Days     int             `json:"hitsLast7Days"`
}

type RulePreviewSample struct {
	ID          string `json:"id"`
	Subject     string `json:"subject"`
	SenderEmail string `json:"senderEmail"`
}

type RulePreviewResult struct {
	HitCount int                 `json:"hitCount"`
	Samples  []RulePreviewSample `json:"samples"`
}

func NormalizeRuleDTO(r *InboxRuleDTO) {
	if r.MatchMode != "OR" {
		r.MatchMode = "AND"
	}
	if strings.TrimSpace(r.AccountScope) == "" {
		r.AccountScope = "all"
	}
	if len(r.Conditions) == 0 && r.ConditionField != "" {
		r.Conditions = []RuleCondition{{
			Field:    r.ConditionField,
			Operator: defaultStr(r.ConditionOperator, "contains"),
			Value:    r.ConditionValue,
		}}
		if strings.TrimSpace(r.AttachmentExt) != "" {
			r.Conditions = append(r.Conditions, RuleCondition{
				Field:    "attachment_ext",
				Operator: "contains",
				Value:    r.AttachmentExt,
			})
		}
	}
	if len(r.Conditions) > 0 && r.ConditionField == "" {
		r.ConditionField = r.Conditions[0].Field
		r.ConditionOperator = r.Conditions[0].Operator
		r.ConditionValue = r.Conditions[0].Value
	}
	if len(r.Actions) == 0 && r.ActionType != "" {
		r.Actions = []RuleAction{{Type: r.ActionType, Target: r.ActionTarget}}
	}
	if len(r.Actions) > 0 && r.ActionType == "" {
		r.ActionType = r.Actions[0].Type
		r.ActionTarget = r.Actions[0].Target
	}
	if strings.TrimSpace(r.ConditionSummary) == "" {
		if strings.EqualFold(strings.TrimSpace(r.ConditionField), "has_attachment") {
			if strings.EqualFold(strings.TrimSpace(r.ConditionValue), "false") || strings.TrimSpace(r.ConditionValue) == "0" {
				r.ConditionSummary = "当不含附件时"
			} else {
				r.ConditionSummary = "当包含附件时"
			}
		} else {
			r.ConditionSummary = fmt.Sprintf("当%s%s“%s”", ruleFieldLabel(r.ConditionField), ruleOperatorLabel(r.ConditionOperator), r.ConditionValue)
		}
	}
	if strings.TrimSpace(r.ActionSummary) == "" {
		label := ruleActionLabel(r.ActionType)
		if target := strings.TrimSpace(r.ActionTarget); target != "" {
			r.ActionSummary = fmt.Sprintf("%s“%s”", label, target)
		} else {
			r.ActionSummary = label
		}
	}
}

func ruleFieldLabel(field string) string {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "sender_email":
		return "发件人邮箱"
	case "sender_domain":
		return "发件人域名"
	case "sender", "from":
		return "发件人"
	case "subject":
		return "主题"
	case "recipient", "to":
		return "收件人"
	case "body":
		return "正文"
	case "has_attachment":
		return "附件"
	case "attachment_ext":
		return "附件扩展名"
	default:
		return "邮件内容"
	}
}

func ruleOperatorLabel(op string) string {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "equals":
		return "等于"
	case "not_contains":
		return "不包含"
	case "starts_with":
		return "开头为"
	case "ends_with":
		return "结尾为"
	case "regex":
		return "匹配"
	default:
		return "包含"
	}
}

func ruleActionLabel(action string) string {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "record":
		return "仅记录命中"
	case "move":
		return "移动到"
	case "archive":
		return "归档"
	case "delete", "trash":
		return "移至回收站"
	case "mark_spam", "spam":
		return "标为垃圾邮件"
	case "mark_read", "read":
		return "标为已读"
	case "star":
		return "标记星标"
	case "add_label", "label":
		return "添加标签"
	default:
		return "处理邮件"
	}
}

func defaultStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
