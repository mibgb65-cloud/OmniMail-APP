package omniagent

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/config"
)

type termExpansion struct {
	Term     string   `json:"term" jsonschema_description:"需要扩展的一个 query 关键词，须与原词相同。"`
	Variants []string `json:"variants" jsonschema_description:"该词的其他表达，可含短语。与原词满足其一即可。"`
}

// 限制一次查询展开的 SQL 条件数量与参数体积，业务词由本次请求决定。
const (
	maxSearchVariants = 16
	maxVariantLength  = 80
)

var errExpansion = fmt.Errorf("alternatives 的每个 term 必须是 query 中不同的原词，所有 variants 合计最多 %d 个非空短语，每个最多 %d 字。", maxSearchVariants, maxVariantLength)

func (a *arguments) validateExpansions() error {
	terms := strings.Fields(a.Query)
	seen := make(map[string]bool)
	count := 0
	for _, group := range a.Alternatives {
		count += len(group.Variants)
		if !slices.Contains(terms, group.Term) || seen[group.Term] || len(group.Variants) == 0 || count > maxSearchVariants || strings.ContainsAny(group.Term, "@[") {
			return errExpansion
		}
		seen[group.Term] = true
		for i, raw := range group.Variants {
			value := strings.TrimSpace(raw)
			if value == "" || !config.ValidAiText(value, maxVariantLength) || strings.ContainsAny(value, "@[\r\n") {
				return errExpansion
			}
			group.Variants[i] = value
		}
	}
	return nil
}

func (a arguments) fixedSearch() searchInput {
	fixed := searchInput{Query: a.Query, Cursor: a.Cursor}
	if a.Cursor != "" {
		return fixed
	}
	fixed.Ref, fixed.History, fixed.Alternatives = a.Ref, a.History, a.Alternatives
	if !a.History {
		fixed.Start, fixed.End = a.Start, a.End
	}
	return fixed
}

// 只扩展指定词，未指定的条件仍须全部满足。稳定的顺序用于识别等价检索。
func searchTerms(query string, expansions []termExpansion) (string, [][]string) {
	byTerm := make(map[string][]string)
	for _, group := range expansions {
		items := append([]string{group.Term}, group.Variants...)
		slices.Sort(items)
		byTerm[group.Term] = slices.Compact(items)
	}
	var required []string
	var alternatives [][]string
	for _, term := range strings.Fields(query) {
		if group, ok := byTerm[term]; ok {
			alternatives = append(alternatives, group)
		} else {
			required = append(required, term)
		}
	}
	return strings.Join(required, " "), alternatives
}

func visibleTerms(text, required string, groups [][]string) bool {
	visible := strings.ToLower(text)
	for _, term := range strings.Fields(strings.ToLower(required)) {
		if !strings.Contains(visible, term) {
			return false
		}
	}
	for _, group := range groups {
		if !slices.ContainsFunc(group, func(term string) bool {
			return strings.Contains(visible, strings.ToLower(term))
		}) {
			return false
		}
	}
	return true
}

// 英文姓名与中文主题常连写。先把实际拆分的关键词展示在授权卡上，再按同一组词检索。
func searchKeywords(raw string) string {
	if !config.ValidAiText(raw, 100) {
		return ""
	}
	raw = strings.Join(strings.Fields(strings.ReplaceAll(raw, `"`, "")), " ")
	return splitSearchKeywords(raw, 100)
}

func splitSearchKeywords(raw string, limit int) string {
	var query strings.Builder
	var prev rune
	for _, ch := range raw {
		if unicode.Is(unicode.Latin, prev) && unicode.Is(unicode.Han, ch) ||
			unicode.Is(unicode.Han, prev) && unicode.Is(unicode.Latin, ch) {
			query.WriteByte(' ')
		}
		query.WriteRune(ch)
		prev = ch
	}
	if utf8.RuneCountInString(query.String()) > limit {
		return raw
	}
	return query.String()
}

// 操作符的值是完整的地址、标签或目录。只拆分自由关键词中的中英文边界。
func mailboxKeywords(query string) (string, error) {
	terms := strings.Fields(query)
	for i, term := range terms {
		if !strings.ContainsAny(term, ":@") {
			terms[i] = splitSearchKeywords(strings.ReplaceAll(term, `"`, ""), 1024)
		}
	}
	normalized := strings.TrimSpace(strings.Join(terms, " "))
	if normalized == "" && len(terms) != 0 {
		return "", errArguments
	}
	return normalized, nil
}
