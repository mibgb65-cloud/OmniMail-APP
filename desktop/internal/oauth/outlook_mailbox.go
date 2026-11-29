package oauth

import (
	"net/mail"
	"regexp"
	"strings"

	"omnimail/internal/apperr"
)

var outlookMailboxDomain = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func normalizeOutlookMailboxHint(provider, raw string) (string, error) {
	invalid := func() (string, error) {
		return "", apperr.New(apperr.CodeInvalidInput, "请输入有效的 Outlook 或 Microsoft 365 完整邮箱地址")
	}
	// 与 OAuth 账户入库的地址长度上限一致，避免授权完成后才因格式拒绝入库。
	if len(raw) > 160 || strings.ContainsAny(raw, "\r\n\x00") {
		return invalid()
	}
	addr := strings.TrimSpace(raw)
	if addr == "" {
		return "", nil
	}
	if provider != "outlook" || strings.IndexFunc(addr, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return invalid()
	}
	addr = strings.ToLower(addr)
	at := strings.LastIndexByte(addr, '@')
	if at < 1 || at > 64 || !outlookMailboxDomain.MatchString(addr[at+1:]) {
		return invalid()
	}
	if parsed, err := mail.ParseAddress(addr); err != nil || parsed.Address != addr {
		return invalid()
	}
	return addr, nil
}

func outlookMailScopes() []string {
	return []string{"offline_access", OutlookScopeIMAP, OutlookScopeSMTP}
}
