package profilemgr

import (
	"omnimail/internal/config"
	"omnimail/internal/security"
)

func (s *Session) OtpToken(settings config.OtpSettings) string {
	if key := settings.OtpTokenKey(); key != "" && s.Vault != nil && security.OSVaultProtectionAvailable() {
		token, _ := s.Vault.Get(key)
		return token
	}
	return ""
}
