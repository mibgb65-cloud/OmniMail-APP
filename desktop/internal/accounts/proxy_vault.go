package accounts

import (
	"database/sql"
	"errors"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/security"
)

type proxyWriter interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func LoadProxy(db *sql.DB, id string) (config.AccountProxy, error) {
	return LoadProxyWithVault(db, registeredVault(db), id)
}

func LoadProxyWithVault(db *sql.DB, vault *security.Vault, id string) (config.AccountProxy, error) {
	p, err := LoadProxyRuntime(db, vault, id)
	if err != nil {
		return config.AccountProxy{}, err
	}
	return p.Sanitized(), nil
}

func LoadProxyRuntime(db *sql.DB, vault *security.Vault, id string) (config.AccountProxy, error) {
	if vault == nil {
		vault = registeredVault(db)
	}
	var hasOverride bool
	var mode, proto, addr, user string
	err := db.QueryRow(`SELECT p.account_id IS NOT NULL, COALESCE(p.mode,''), COALESCE(p.protocol,''), COALESCE(p.address,''), COALESCE(p.username,'')
		FROM accounts a LEFT JOIN account_proxies p ON p.account_id=a.id WHERE a.id=?`, id).
		Scan(&hasOverride, &mode, &proto, &addr, &user)
	if errors.Is(err, sql.ErrNoRows) {
		return config.AccountProxy{}, apperr.New(apperr.CodeNotFound, "邮箱账户不存在")
	}
	if err != nil {
		return config.AccountProxy{}, err
	}
	if !hasOverride {
		return config.AccountProxy{Mode: config.AccountProxyInherit}, nil
	}
	raw := config.AccountProxy{Mode: mode, Protocol: proto, Address: addr, Username: user}
	if mode == config.ProxyModeCustom && user != "" && vault != nil {
		if secret, ok := vault.Get(VaultProxyPassKey(id)); ok && secret != "" {
			raw.Password = secret
			raw.HasPassword = true
		}
	}
	p, err := config.NormalizeAccountProxy(raw)
	if err != nil {
		return config.AccountProxy{}, apperr.New(apperr.CodeProxyUnreachable, "账户代理配置无效，请重新设置")
	}
	return p, nil
}

func ProxyForRequest(db *sql.DB, id string, draft *config.AccountProxy) (config.AccountProxy, error) {
	return ResolveDraftProxy(db, registeredVault(db), id, draft)
}

func ResolveDraftProxy(db *sql.DB, vault *security.Vault, id string, draft *config.AccountProxy) (config.AccountProxy, error) {
	if vault == nil {
		vault = registeredVault(db)
	}
	if draft == nil {
		if id != "" {
			return LoadProxyRuntime(db, vault, id)
		}
		return config.NormalizeAccountProxy(config.AccountProxy{})
	}
	p, err := config.NormalizeAccountProxy(*draft)
	if err != nil {
		return config.AccountProxy{}, err
	}
	if p.Mode != config.ProxyModeCustom || p.Username == "" || p.Password != "" || p.ClearPassword {
		p.HasPassword = p.Password != ""
		return p, nil
	}
	if p.CopyFromAccountID != "" {
		src, sErr := LoadProxyRuntime(db, vault, p.CopyFromAccountID)
		if sErr != nil || src.Mode != config.ProxyModeCustom || src.Protocol != p.Protocol || src.Address != p.Address || src.Username != p.Username {
			return config.AccountProxy{}, apperr.New(apperr.CodeInvalidInput, "复制来源邮箱的代理配置不匹配，请重新选择或填写代理密码")
		}
		p.Password = src.Password
		p.HasPassword = src.Password != ""
		return p, nil
	}
	if id != "" {
		if saved, lErr := LoadProxyRuntime(db, vault, id); lErr == nil &&
			saved.Mode == config.ProxyModeCustom && saved.Address == p.Address && saved.Username == p.Username && saved.Password != "" {
			p.Password = saved.Password
			p.HasPassword = true
			return p, nil
		}
	}
	p.HasPassword = false
	return p, nil
}

func SaveProxy(db proxyWriter, id string, p config.AccountProxy) error {
	return SaveProxyRow(db, id, p)
}

func SaveProxyRow(db proxyWriter, id string, p config.AccountProxy) error {
	norm, err := config.NormalizeAccountProxy(p)
	if err != nil {
		return err
	}
	if !norm.HasOverride() {
		_, err = db.Exec(`DELETE FROM account_proxies WHERE account_id=?`, id)
		return err
	}
	if norm.Mode == config.ProxyModeOff {
		_, err = db.Exec(`INSERT INTO account_proxies(account_id, mode, protocol, address, username) VALUES(?, 'off', '', '', '')
			ON CONFLICT(account_id) DO UPDATE SET mode='off', protocol='', address='', username=''`, id)
		return err
	}
	_, err = db.Exec(`INSERT INTO account_proxies(account_id, mode, protocol, address, username) VALUES(?, 'custom', ?, ?, ?)
		ON CONFLICT(account_id) DO UPDATE SET mode='custom', protocol=excluded.protocol, address=excluded.address, username=excluded.username`,
		id, norm.Protocol, norm.Address, norm.Username)
	return err
}

func SyncProxyVault(vault *security.Vault, id string, p config.AccountProxy) error {
	if p.Mode == config.ProxyModeCustom && p.Password != "" {
		if vault == nil {
			return apperr.New(apperr.CodeInvalidInput, "本地加密凭据盒不可用，无法保存代理密码")
		}
		return vault.Set(VaultProxyPassKey(id), p.Password)
	}
	if vault != nil {
		return vault.Delete(VaultProxyPassKey(id))
	}
	return nil
}

func UpdateProxy(db *sql.DB, id string, draft config.AccountProxy) error {
	return UpdateProxyWithVault(db, registeredVault(db), id, draft)
}

func UpdateProxyWithVault(db *sql.DB, vault *security.Vault, id string, draft config.AccountProxy) error {
	if vault == nil {
		vault = registeredVault(db)
	}
	resolved, err := ResolveDraftProxy(db, vault, id, &draft)
	if err != nil {
		return err
	}
	if resolved.Mode == config.ProxyModeCustom && resolved.Password != "" && vault == nil {
		return apperr.New(apperr.CodeInvalidInput, "本地加密凭据盒不可用，无法保存代理密码")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := SaveProxyRow(tx, id, resolved); err != nil {
		return err
	}
	if err := SyncProxyVault(vault, id, resolved); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	RevokeProxy(db, id)
	return nil
}
