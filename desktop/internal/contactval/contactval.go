package contactval

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxStoredBytes 是读取历史或同步数据时单个字段的安全上限；整体快照另有 8 MiB 限制。
const MaxStoredBytes = 8 << 20

// 新输入联系人的字段长度上限，与 vCard 导入保持一致。
const (
	MaxNameRunes    = 200
	MaxCompanyRunes = 200
	MaxTitleRunes   = 120
	MaxPhoneRunes   = 64
	MaxNoteRunes    = 4000
)

// NormalizeEmail 校验并规范化新输入的邮箱地址，拒绝空格、控制字符、非法域名和过长地址。
func NormalizeEmail(value string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(value))
	if email == "" || len(email) > 254 || strings.IndexFunc(email, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0 {
		return "", false
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || parsed.Name != "" {
		return "", false
	}
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || at == len(email)-1 || at > 64 || len(email)-at-1 > 253 {
		return "", false
	}
	domain := email[at+1:]
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
		return "", false
	}
	for _, label := range strings.Split(domain, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", false
		}
	}
	return email, true
}

// ValidNewText 校验新输入文本：合法 UTF-8、不含控制字符（备注允许换行）且不超过字符上限。
func ValidNewText(value string, maxRunes int, allowNewlines bool) bool {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxRunes {
		return false
	}
	for _, r := range value {
		if allowNewlines && r == '\n' {
			continue
		}
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// ValidStoredAddress 兼容旧版本已写入的异常地址（包括控制字符），仅限制非空和大小。
// 实际发信入队与 MIME 构建仍由 mailproto 的严格收件人校验负责。
func ValidStoredAddress(value string) bool {
	return value != "" && len(value) <= MaxStoredBytes
}

// ValidStoredText 保留旧版本已写入的文本字段内容（包括 NUL 等控制字符），仅限制大小。
func ValidStoredText(value string) bool {
	return len(value) <= MaxStoredBytes
}
