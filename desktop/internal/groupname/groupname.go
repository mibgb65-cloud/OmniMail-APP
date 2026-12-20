package groupname

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxRunes 是新输入分组名称允许的最大字符数。
const MaxRunes = 80

func Canonical(name string) string {
	return strings.TrimSpace(name)
}

// Valid 校验新输入的分组名称：长度 1 至 80 个字符、合法 UTF-8 且不含控制字符。
func Valid(name string) bool {
	name = Canonical(name)
	return name != "" &&
		utf8.ValidString(name) &&
		utf8.RuneCountInString(name) <= MaxRunes &&
		strings.IndexFunc(name, unicode.IsControl) < 0
}

// ValidStored 用于读取历史数据：保留旧版本已存入的超长分组名，仍要求非空且不含控制字符。
func ValidStored(name string) bool {
	name = Canonical(name)
	return name != "" &&
		utf8.ValidString(name) &&
		strings.IndexFunc(name, unicode.IsControl) < 0
}

// Same 使用 Go 的 Unicode 大小写折叠比较，避免 SQLite NOCASE/lower 只覆盖 ASCII。
func Same(a, b string) bool {
	return strings.EqualFold(Canonical(a), Canonical(b))
}

func Index(names []string, target string) int {
	target = Canonical(target)
	if target == "" {
		return -1
	}
	for i, name := range names {
		if strings.EqualFold(Canonical(name), target) {
			return i
		}
	}
	return -1
}

// Dedupe 合并历史分组别名，保留首个出现的写法；不因长度上限丢弃旧数据。
func Dedupe(names []string) []string {
	out := make([]string, 0, len(names))
	for _, raw := range names {
		name := Canonical(raw)
		if !ValidStored(name) || Index(out, name) >= 0 {
			continue
		}
		out = append(out, name)
	}
	return out
}

// Resolve 返回 name 在 canonical 中的规范名称；未命中时返回去空白后的历史有效名称。
func Resolve(canonical []string, name string) (string, bool) {
	name = Canonical(name)
	if !ValidStored(name) {
		return "", false
	}
	if i := Index(canonical, name); i >= 0 {
		return canonical[i], true
	}
	return name, true
}
