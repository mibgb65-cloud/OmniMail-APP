package search

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

const MaxMailboxKeywords = 32

// MailboxFilter 只用于本机邮件检索。批量关键词按字段合并后再和其他筛选条件取交集。
type MailboxFilter struct {
	Sender   string   `json:"sender,omitempty"`
	Subject  string   `json:"subject,omitempty"`
	Keywords []string `json:"keywords,omitempty"`
	Field    string   `json:"field,omitempty"`
	Match    string   `json:"match,omitempty"`
}

// 与 SQLite 默认 LIKE 的 ASCII 大小写规则一致，其他字符按原文匹配。
func FoldMailboxTerm(value string) string {
	return strings.Map(func(ch rune) rune {
		if 'A' <= ch && ch <= 'Z' {
			return ch + ('a' - 'A')
		}
		return ch
	}, strings.TrimSpace(value))
}

func (f *MailboxFilter) Normalize() error {
	if len(f.Keywords) == 0 && (f.Field != "" || f.Match != "") {
		return apperr.New(apperr.CodeInvalidInput, "指定 field 或 match 时，请同时传入 keywords 数组。")
	}
	if len(f.Keywords) > MaxMailboxKeywords || !slices.Contains([]string{"", "any", "sender", "subject", "recipient"}, f.Field) || !slices.Contains([]string{"", "any", "all"}, f.Match) {
		return apperr.New(apperr.CodeInvalidInput, "请核对批量关键词的数量、字段和匹配方式")
	}
	for _, v := range append([]string{f.Sender, f.Subject}, f.Keywords...) {
		if len(v) > 1024 || !utf8.ValidString(v) || strings.IndexFunc(v, unicode.IsControl) >= 0 || v != "" && strings.TrimSpace(v) == "" {
			return apperr.New(apperr.CodeInvalidInput, "请核对检索词的长度与内容")
		}
	}
	f.Sender, f.Subject = FoldMailboxTerm(f.Sender), FoldMailboxTerm(f.Subject)
	for i, word := range f.Keywords {
		if word == "" {
			return apperr.New(apperr.CodeInvalidInput, "批量检索词不能为空")
		}
		f.Keywords[i] = FoldMailboxTerm(word)
	}
	slices.Sort(f.Keywords)
	f.Keywords = slices.Compact(f.Keywords)
	if f.Match == "any" || len(f.Keywords) < 2 {
		f.Match = ""
	}
	if f.Field == "any" {
		f.Field = ""
	}
	if len(f.Keywords) == 1 {
		if f.Field == "sender" && f.Sender == "" {
			f.Sender, f.Field, f.Keywords = f.Keywords[0], "", nil
		}
		if f.Field == "subject" && f.Subject == "" {
			f.Subject, f.Field, f.Keywords = f.Keywords[0], "", nil
		}
	}
	return nil
}

func mailboxSender(term string) (string, []any) {
	like := "%" + escapeLike.Replace(term) + "%"
	// 名称可来自原信或联系人。直接指定地址时只匹配发件地址，避免扩大到同名联系人。
	if strings.Contains(term, "@") {
		return `m.sender_email LIKE ? ESCAPE '\'`, []any{like}
	}
	return `(m.sender_email LIKE ? ESCAPE '\' OR m.sender_name LIKE ? ESCAPE '\' OR lower(trim(m.sender_email)) IN (
 SELECT lower(c.email) FROM contacts c WHERE c.is_blocked=0 AND c.email<>'' AND c.name LIKE ? ESCAPE '\'
 UNION SELECT lower(a.email) FROM contact_aliases a JOIN contacts c ON c.id=a.contact_id WHERE c.is_blocked=0 AND c.name LIKE ? ESCAPE '\'))`, []any{like, like, like, like}
}

func (f MailboxFilter) predicate(body bool) (string, []any, error) {
	f.Keywords = slices.Clone(f.Keywords)
	if err := f.Normalize(); err != nil {
		return "", nil, err
	}
	var where string
	var args []any
	if f.Sender != "" {
		sql, values := mailboxSender(f.Sender)
		where += " AND " + sql
		args = append(args, values...)
	}
	if f.Subject != "" {
		where += ` AND m.subject LIKE ? ESCAPE '\'`
		args = append(args, "%"+escapeLike.Replace(f.Subject)+"%")
	}
	var parts []string
	for _, term := range f.Keywords {
		like := "%" + escapeLike.Replace(term) + "%"
		var sql string
		var values []any
		switch f.Field {
		case "sender":
			sql, values = mailboxSender(term)
		case "subject":
			sql, values = `m.subject LIKE ? ESCAPE '\'`, []any{like}
		case "recipient":
			sql, values = `(m.to_json LIKE ? ESCAPE '\' OR m.cc_json LIKE ? ESCAPE '\' OR m.bcc_json LIKE ? ESCAPE '\')`, []any{like, like, like}
		default:
			sql, values = literalTerm(term, body)
		}
		parts = append(parts, sql)
		args = append(args, values...)
	}
	if len(parts) > 0 {
		op := " OR "
		if f.Match == "all" {
			op = " AND "
		}
		where += " AND (" + strings.Join(parts, op) + ")"
	}
	return where, args, nil
}
