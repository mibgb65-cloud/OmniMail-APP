package conditions

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

func exactField(field string) bool {
	switch field {
	case "sender_email", "sender_domain", "attachment_ext", "account", "folder", "label", "rule", "contact_group", "recipient_group", "contact", "draft_mode", "rsvp", "changed_value", "source_task":
		return true
	}
	return false
}

func fieldType(field string) string {
	switch field {
	case "sender", "from", "sender_email", "sender_domain", "company", "contact_group", "recipient_group", "recipient", "to", "cc", "subject", "body", "attachment_ext", "attachment_name", "language", "kind", "when", "account", "contact":
		return "text"
	case "has_attachment", "vip", "direct", "cc_only", "automated", "reply", "forward", "invitation":
		return "bool"
	case "attachment_count", "attachment_size", "hour", "weekday", "participant_count":
		return "number"
	}
	return ""
}

func Type(field string) string {
	if t := fieldType(field); t != "" {
		return t
	}
	switch field {
	case "bcc", "folder", "label", "rule", "security", "draft_mode", "rsvp", "organizer", "attendee", "changed_value", "source_task", "title", "direction", "keyword":
		return "text"
	case "unread", "starred", "answered", "waiting", "snoozed", "suspicious", "completed", "conflict", "first_contact", "smart_filed":
		return "bool"
	case "age_hours", "thread_count", "size", "date_ms":
		return "number"
	}
	return ""
}

func invalid(msg string) error { return apperr.New(apperr.CodeInvalidInput, msg) }

// 条件树由桌面表单和外部提案共同传入。空子组不能按全部匹配处理。
func Validate(nodes []Condition, mode string, inbox bool) error {
	budget := 64
	return validateGroup(nodes, mode, inbox, 0, &budget)
}

func validateGroup(nodes []Condition, mode string, inbox bool, depth int, budget *int) error {
	*budget -= len(nodes)
	if depth > 4 || *budget < 0 || mode != "AND" && mode != "OR" {
		return invalid("条件组合无效，最多 64 项、4 层子组")
	}
	for _, c := range nodes {
		if c.Mode != "" || len(c.Children) > 0 {
			if c.Field != "" || c.Operator != "" || c.Value != "" || len(c.Children) == 0 {
				return invalid("请填写子组中的匹配条件")
			}
			if err := validateGroup(c.Children, c.Mode, inbox, depth+1, budget); err != nil {
				return err
			}
			continue
		}
		if err := validateLeaf(c, inbox); err != nil {
			return err
		}
	}
	return nil
}

func validateLeaf(c Condition, inbox bool) error {
	kind := Type(c.Field)
	if kind == "" || inbox && fieldType(c.Field) == "" {
		return invalid("请选择可用的匹配字段")
	}
	val := strings.TrimSpace(c.Value)
	if !utf8.ValidString(val) || len(val) > 4096 || strings.ContainsRune(val, 0) || val == "" && c.Field != "has_attachment" {
		return invalid("请填写有效的匹配值")
	}
	switch c.Operator {
	case "", "equals", "not_equals":
	case "contains":
		if kind == "number" {
			return invalid("请选择数值比较方式")
		}
	case "in", "not_in", "contains_any":
		if kind != "text" || len(splitValues(val)) == 0 {
			return invalid("请填写有效的匹配列表")
		}
	case "not_contains", "starts_with", "ends_with":
		if kind != "text" {
			return invalid("请选择有效的文本条件")
		}
	case "regex":
		if kind != "text" || len(c.Value) > 512 {
			return invalid("正则表达式无效或过长")
		}
		if _, err := regexp.Compile("(?i)" + c.Value); err != nil {
			return invalid("正则表达式无效或过长")
		}
	case "gt", "gte", "lt", "lte":
		if kind != "number" {
			return invalid("请选择有效的数值条件")
		}
	default:
		return invalid("未知匹配方式")
	}
	if kind == "number" {
		if n, err := strconv.ParseInt(val, 10, 64); err != nil || n < 0 || c.Field == "hour" && n > 23 || c.Field == "weekday" && n > 6 || c.Field == "age_hours" && n >= 3000000 {
			return invalid("请输入范围内的非负整数")
		}
	}
	if kind == "bool" && val != "true" && val != "false" && val != "0" && val != "1" && val != "" {
		return invalid("请选择是或否")
	}
	if exactField(c.Field) && (c.Operator == "contains" || c.Operator == "equals" || c.Operator == "" || c.Operator == "in" || c.Operator == "not_in" || c.Operator == "not_equals") {
		values := []string{val}
		if c.Operator == "in" || c.Operator == "not_in" {
			values = splitValues(val)
		}
		for _, item := range values {
			item = strings.TrimSpace(item)
			if c.Field == "sender_email" {
				user, domain, ok := strings.Cut(item, "@")
				if !ok || user == "" || domain == "" || strings.Contains(domain, "@") || strings.ContainsAny(item, " <>\r\n\t") {
					return invalid("请填写完整的发件人邮箱地址")
				}
			}
			if c.Field == "sender_domain" {
				d := strings.TrimPrefix(item, "@")
				if d == "" || strings.ContainsAny(d, "@ /\t\r\n") {
					return invalid("请填写有效的发件人域名")
				}
			}
		}
	}
	return nil
}
