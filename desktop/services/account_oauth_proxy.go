package services

import (
	"database/sql"
	"net/mail"
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/security"
)

func oauthProxyTarget(db *sql.DB, provider, email, id string, draft *config.AccountProxy) (string, string, config.AccountProxy, error) {
	return oauthProxyTargetWithVault(db, nil, provider, email, id, draft)
}

func oauthProxyTargetWithVault(
	db *sql.DB, vault *security.Vault, provider, email, id string, draft *config.AccountProxy,
) (string, string, config.AccountProxy, error) {
	if len(email) > 160 || strings.ContainsAny(email, "\x00\r\n") {
		return "", "", config.AccountProxy{}, oauthMailboxHintError()
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email != "" {
		parsed, err := mail.ParseAddress(email)
		if err != nil || strings.ToLower(parsed.Address) != email {
			return "", "", config.AccountProxy{}, oauthMailboxHintError()
		}
	}
	var normDraft config.AccountProxy
	if draft != nil {
		var err error
		normDraft, err = config.NormalizeAccountProxy(*draft)
		if err != nil {
			return "", "", config.AccountProxy{}, err
		}
	}
	if id == "" && email == "" && !normDraft.IsDedicated() {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM account_proxies p JOIN accounts a ON a.id=p.account_id WHERE a.provider=? AND p.mode='custom'`, provider).
			Scan(&count); err != nil {
			return "", "", config.AccountProxy{}, err
		}
		if count != 0 {
			return "", "", config.AccountProxy{}, oauthMailboxHintError()
		}
	}
	if id == "" && email != "" {
		acc, exists, err := findOAuthAccountByEmail(db, vault, provider, email)
		if err != nil {
			return "", "", config.AccountProxy{}, err
		}
		if exists {
			id = acc.ID
			if draft == nil || !normDraft.HasOverride() {
				draft = nil
			}
		}
	}
	if id != "" {
		acc, err := accounts.GetByID(db, vault, id)
		if err != nil {
			return "", "", config.AccountProxy{}, err
		}
		if acc.Provider != provider {
			return "", "", config.AccountProxy{}, invalidAccountProtocol()
		}
		if email == "" {
			email = acc.Email
		}
		if draft == nil {
			p, lErr := accounts.LoadProxyRuntime(db, vault, id)
			return id, email, p, lErr
		}
	}
	p, err := accounts.ResolveDraftProxy(db, vault, id, draft)
	return id, email, p, err
}

func oauthMailboxHintError() error {
	return apperr.New(apperr.CodeOAuthMailboxRequired, "请输入有效的授权邮箱地址，以便使用正确的账户代理")
}

func findOAuthAccountByEmail(db *sql.DB, vault *security.Vault, provider, email string) (accounts.EmailAccountDTO, bool, error) {
	acc, exists, err := accounts.FindByEmail(db, vault, email)
	if err != nil || exists || provider != "gmail" {
		return acc, exists, err
	}
	list, err := accounts.List(db, vault)
	if err != nil {
		return accounts.EmailAccountDTO{}, false, err
	}
	for _, item := range list {
		if item.Provider == "gmail" && sameOAuthMailbox("gmail", email, item.Email) {
			return item, true, nil
		}
	}
	return accounts.EmailAccountDTO{}, false, nil
}

func sameOAuthMailbox(provider, expected, actual string) bool {
	if expected == "" {
		return true
	}
	if strings.EqualFold(expected, actual) {
		return true
	}
	if provider == "gmail" {
		return canonicalGmailAddress(expected) == canonicalGmailAddress(actual)
	}
	return false
}

func canonicalGmailAddress(raw string) string {
	local, domain, ok := strings.Cut(strings.ToLower(strings.TrimSpace(raw)), "@")
	if !ok {
		return strings.ToLower(strings.TrimSpace(raw))
	}
	if domain == "googlemail.com" {
		domain = "gmail.com"
	}
	if domain != "gmail.com" {
		return local + "@" + domain
	}
	if base, _, hasPlus := strings.Cut(local, "+"); hasPlus {
		local = base
	}
	return strings.ReplaceAll(local, ".", "") + "@gmail.com"
}

func verifyOAuthProxyTarget(db *sql.DB, email, id string, used config.AccountProxy) bool {
	return verifyOAuthProxyTargetForFlow(db, "", email, id, used, false)
}

func verifyOAuthProxyTargetForFlow(db *sql.DB, provider, email, id string, used config.AccountProxy, allowProxyUpdate bool) bool {
	acc, exists, err := findOAuthAccountByEmail(db, nil, provider, email)
	if err != nil || (id != "" && (!exists || acc.ID != id)) {
		return false
	}
	if !exists || allowProxyUpdate {
		return true
	}
	p, err := accounts.LoadProxy(db, acc.ID)
	return err == nil && p == used.Sanitized()
}
