package mailproto

import (
	"fmt"
	stdmail "net/mail"
	"strings"

	"github.com/emersion/go-message/mail"

	"omnimail/internal/apperr"
)

// IsValidEmailAddress 校验单个纯邮箱地址是否符合 RFC 5322 基本语法且包含有效域名。
func IsValidEmailAddress(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || strings.ContainsAny(s, " \t\r\n<>\"',;") {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return false
		}
	}
	at := strings.IndexByte(s, '@')
	if at <= 0 || at != strings.LastIndexByte(s, '@') || at >= len(s)-1 {
		return false
	}
	domain := s[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
	}
	parsed, err := stdmail.ParseAddress("<" + s + ">")
	return err == nil && strings.EqualFold(strings.TrimSpace(parsed.Address), s)
}

// ParseValidRecipients 解析并过滤收件人字符串列表，仅保留通过邮箱地址校验的有效收件人。
func ParseValidRecipients(items []string) []*mail.Address {
	var out []*mail.Address
	for _, raw := range items {
		normalized := strings.ReplaceAll(raw, "\r\n", "\n")
		for _, line := range strings.Split(normalized, "\n") {
			for _, seg := range splitAddressSegments(line) {
				s := strings.TrimSpace(seg)
				if s == "" {
					continue
				}
				if parsed, err := stdmail.ParseAddress(s); err == nil && IsValidEmailAddress(parsed.Address) {
					out = append(out, &mail.Address{
						Name:    strings.TrimSpace(parsed.Name),
						Address: strings.ToLower(strings.TrimSpace(parsed.Address)),
					})
					continue
				}
				for _, addr := range ParseAddressHeader(s, "") {
					if !IsValidEmailAddress(addr.Email) {
						continue
					}
					name := ""
					if strings.Contains(s, "<") && !strings.EqualFold(addr.Name, addr.Email) {
						name = strings.TrimSpace(addr.Name)
					}
					out = append(out, &mail.Address{
						Name:    name,
						Address: strings.ToLower(strings.TrimSpace(addr.Email)),
					})
				}
			}
		}
	}
	return out
}

// ValidateOutgoingRecipients 在入队和构建 MIME 前统一校验至少存在一位有效收件人。
func ValidateOutgoingRecipients(to, cc, bcc []string) (toList, ccList, bccList []*mail.Address, err error) {
	toList = ParseValidRecipients(to)
	ccList = ParseValidRecipients(cc)
	bccList = ParseValidRecipients(bcc)
	if len(toList)+len(ccList)+len(bccList) == 0 {
		return nil, nil, nil, apperr.New(apperr.CodeInvalidInput, "请至少填写一位有效收件人")
	}
	return toList, ccList, bccList, nil
}

// ParseReplyToHeader 从原始邮件头中展开并解析有效的 Reply-To 地址列表。
func ParseReplyToHeader(rawHeaders string) []EmailAddress {
	hint := DetectHeaderCharsetHint(rawHeaders)
	return filterValidEmailAddrs(parseHeaderKeyVals(ExtractRawHeaderValues(rawHeaders, "Reply-To"), hint))
}

// ResolveReplyTargets 统一解析回复目标地址：优先使用有效的 Reply-To，其次回退至有效 From 地址。
func ResolveReplyTargets(rawHeaders, senderName, senderEmail string) []EmailAddress {
	if replyTo := ParseReplyToHeader(rawHeaders); len(replyTo) > 0 {
		return replyTo
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(senderEmail))
	if IsValidEmailAddress(cleanEmail) {
		return []EmailAddress{{Name: strings.TrimSpace(senderName), Email: cleanEmail}}
	}
	hint := DetectHeaderCharsetHint(rawHeaders)
	if parsedSender := filterValidEmailAddrs(ParseAddressHeader(senderEmail, hint)); len(parsedSender) > 0 {
		if strings.TrimSpace(senderName) != "" && parsedSender[0].Name == "" {
			parsedSender[0].Name = strings.TrimSpace(senderName)
		}
		return parsedSender
	}
	if fromAddrs := filterValidEmailAddrs(parseHeaderKeyVals(ExtractRawHeaderValues(rawHeaders, "From"), hint)); len(fromAddrs) > 0 {
		return fromAddrs
	}
	return nil
}

// FormatRecipientDisplay 将有效地址格式化为展示与发信字符串；邮箱无效时返回空字符串。
func FormatRecipientDisplay(name, email string) string {
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if !IsValidEmailAddress(cleanEmail) {
		return ""
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || strings.EqualFold(cleanName, cleanEmail) {
		return cleanEmail
	}
	if strings.ContainsAny(cleanName, ",;\"<>") {
		escaped := strings.ReplaceAll(strings.ReplaceAll(cleanName, `\`, `\\`), `"`, `\"`)
		return fmt.Sprintf(`"%s" <%s>`, escaped, cleanEmail)
	}
	return fmt.Sprintf("%s <%s>", cleanName, cleanEmail)
}

// FormatReplyTargetList 将地址列表格式化并按邮箱去重，始终返回非 nil 切片。
func FormatReplyTargetList(addrs []EmailAddress) []string {
	out := make([]string, 0, len(addrs))
	seen := make(map[string]bool, len(addrs))
	for _, a := range addrs {
		email := strings.ToLower(strings.TrimSpace(a.Email))
		if !IsValidEmailAddress(email) || seen[email] {
			continue
		}
		seen[email] = true
		if formatted := FormatRecipientDisplay(a.Name, email); formatted != "" {
			out = append(out, formatted)
		}
	}
	return out
}

func filterValidEmailAddrs(in []EmailAddress) []EmailAddress {
	var out []EmailAddress
	seen := make(map[string]bool, len(in))
	for _, a := range in {
		email := strings.ToLower(strings.TrimSpace(a.Email))
		if !IsValidEmailAddress(email) || seen[email] {
			continue
		}
		seen[email] = true
		name := strings.TrimSpace(a.Name)
		if at := strings.IndexByte(email, '@'); at > 0 && name == email[:at] {
			// 避免将 ParseAddressHeader 兜底补出的小写 local-part 当作显示名
			name = ""
		}
		out = append(out, EmailAddress{Name: name, Email: email})
	}
	return out
}
