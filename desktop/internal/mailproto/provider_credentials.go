package mailproto

import "strings"

func NormalizeAccountSecret(provider, email, secret string) string {
	trimmed := strings.TrimSpace(secret)
	lowerEmail := strings.ToLower(strings.TrimSpace(email))
	if provider == "gmail" || strings.HasSuffix(lowerEmail, "@gmail.com") || strings.HasSuffix(lowerEmail, "@googlemail.com") {
		if noSpaces := strings.Join(strings.Fields(trimmed), ""); len(noSpaces) == 16 {
			return noSpaces
		}
	}
	return trimmed
}

func ShouldSendIMAPID(provider, imapHost string) bool {
	if provider == "netease" || provider == "netease_exmail" {
		return true
	}
	h := strings.ToLower(strings.TrimSpace(imapHost))
	return strings.HasSuffix(h, ".qiye.163.com") || strings.HasSuffix(h, ".163.com") || strings.HasSuffix(h, ".126.com") || strings.HasSuffix(h, ".yeah.net")
}
