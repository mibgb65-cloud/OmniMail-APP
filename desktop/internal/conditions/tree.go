// Package conditions 供收件规则、自动化预览和后台执行共用同一套字段与匹配语义。
package conditions

import (
	"regexp"
	"strconv"
	"strings"

	"omnimail/internal/groupname"
)

type Condition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    string      `json:"value"`
	Mode     string      `json:"mode,omitempty"`
	Negate   bool        `json:"negate,omitempty"`
	Children []Condition `json:"children,omitempty"`
}

type Values map[string][]string

func (v Values) Set(key, value string)          { v[key] = []string{value} }
func (v Values) Flag(key string, value bool)    { v.Set(key, strconv.FormatBool(value)) }
func (v Values) Number(key string, value int64) { v.Set(key, strconv.FormatInt(value, 10)) }
func (v Values) First(key string) string {
	if len(v[key]) == 0 {
		return ""
	}
	return v[key][0]
}

func Uses(nodes []Condition, fields ...string) bool {
	for _, c := range nodes {
		for _, field := range fields {
			if c.Field == field {
				return true
			}
		}
		if Uses(c.Children, fields...) {
			return true
		}
	}
	return false
}

func Match(nodes []Condition, mode string, v Values) bool {
	anyOf := mode == "OR"
	for _, c := range nodes {
		var ok bool
		if len(c.Children) > 0 {
			ok = Match(c.Children, c.Mode, v)
		} else {
			ok = matchLeaf(c, v)
		}
		if c.Negate {
			ok = !ok
		}
		if ok == anyOf {
			return anyOf
		}
	}
	return !anyOf
}

func splitValues(s string) []string {
	var terms []string
	for _, item := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(",，;；\n", r) }) {
		if item = strings.TrimSpace(item); item != "" {
			terms = append(terms, item)
		}
	}
	return terms
}

func matchLeaf(c Condition, v Values) bool {
	values, exists := v[c.Field]
	if !exists {
		return false
	}
	term := strings.ToLower(strings.TrimSpace(c.Value))
	op := c.Operator
	if op == "" {
		op = "contains"
	}
	if Type(c.Field) == "bool" {
		if term == "0" {
			term = "false"
		} else if term == "" || term == "1" {
			term = "true"
		}
		if op == "contains" {
			op = "equals"
		}
	}
	if (exactField(c.Field) || Type(c.Field) == "number") && op == "contains" {
		op = "equals"
	}
	if Type(c.Field) == "number" {
		if n, err := strconv.ParseInt(term, 10, 64); err == nil {
			term = strconv.FormatInt(n, 10)
		}
	}
	negative := op == "not_contains" || op == "not_equals" || op == "not_in"
	op = strings.TrimPrefix(op, "not_")
	// 保留原始字符交给分组目录的比较函数，先转小写会混淆 İ 与 i 等独立组名。
	if (c.Field == "contact_group" || c.Field == "recipient_group") && (op == "equals" || op == "in") {
		names := []string{c.Value}
		if op == "in" {
			names = splitValues(c.Value)
		}
		for _, name := range names {
			if groupname.Index(values, name) >= 0 {
				return !negative
			}
		}
		return negative
	}
	for _, raw := range values {
		actual := strings.ToLower(raw)
		if compare(actual, op, term, c) {
			return !negative
		}
	}
	return negative
}

func compare(actual, op, term string, c Condition) bool {
	if op == "in" || op == "contains_any" {
		next := "equals"
		if op == "contains_any" {
			next = "contains"
		}
		for _, s := range splitValues(term) {
			if value := strings.TrimSpace(s); value != "" && compare(actual, next, value, c) {
				return true
			}
		}
		return false
	}
	if c.Field == "sender_domain" {
		term = strings.TrimPrefix(term, "@")
	}
	if c.Field == "attachment_ext" {
		term = strings.TrimPrefix(term, ".")
	}
	switch op {
	case "equals":
		return actual == term
	case "contains":
		return strings.Contains(actual, term)
	case "starts_with":
		return strings.HasPrefix(actual, term)
	case "ends_with":
		return strings.HasSuffix(actual, term)
	case "regex":
		re, err := regexp.Compile("(?i)" + c.Value)
		return err == nil && re.MatchString(actual)
	case "gt", "gte", "lt", "lte":
		n, err := strconv.ParseInt(actual, 10, 64)
		if err != nil {
			return false
		}
		threshold, err := strconv.ParseInt(term, 10, 64)
		if err != nil {
			return false
		}
		switch op {
		case "gt":
			return n > threshold
		case "gte":
			return n >= threshold
		case "lt":
			return n < threshold
		case "lte":
			return n <= threshold
		}
	}
	return false
}
