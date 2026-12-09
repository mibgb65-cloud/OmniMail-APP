package accounts

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

var accountIDSeq atomic.Uint64

func nextAccountID() string {
	return fmt.Sprintf("acc-%d-%d", time.Now().UnixMilli()%1_000_000_000, accountIDSeq.Add(1))
}

func List(db *sql.DB, vault *security.Vault) ([]EmailAccountDTO, error) {
	rows, err := db.Query(accountBaseSelectSQL + ` ORDER BY a.is_default DESC, a.created_at ASC, a.rowid ASC`)
	if err != nil {
		return nil, err
	}
	out := make([]EmailAccountDTO, 0)
	for rows.Next() {
		item, err := scanAccountBaseRow(rows, vault)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(out) == 0 {
		return out, nil
	}
	statsMap, err := loadAccountStatsMap(db, "")
	if err != nil {
		return nil, err
	}
	for i := range out {
		applyAccountStats(&out[i], statsMap[out[i].ID])
	}
	return out, nil
}

func GetByID(db *sql.DB, vault *security.Vault, accountID string) (EmailAccountDTO, error) {
	item, err := querySingleAccount(db, vault, accountID)
	if err != nil {
		return EmailAccountDTO{}, err
	}
	if statsMap, err := loadAccountStatsMap(db, accountID); err == nil {
		applyAccountStats(&item, statsMap[accountID])
	}
	return item, nil
}

// ResolveEndpointConfig 从数据库与 DPAPI Vault 组装协议栈连接参数，绝不暴露给前端。
func ResolveEndpointConfig(
	ctx context.Context,
	db *sql.DB,
	vault *security.Vault,
	tm *oauth.TokenManager,
	accountID string,
) (mailproto.EndpointConfig, EmailAccountDTO, error) {
	return ResolveEndpointForProxy(ctx, db, vault, tm, accountID, nil)
}

func ResolveEndpointForProxy(
	ctx context.Context, db *sql.DB, vault *security.Vault, tm *oauth.TokenManager,
	accountID string, draft *config.AccountProxy,
) (mailproto.EndpointConfig, EmailAccountDTO, error) {
	dto, err := querySingleAccount(db, vault, accountID)
	if err != nil {
		return mailproto.EndpointConfig{}, EmailAccountDTO{}, err
	}
	if IsLocalArchive(dto) {
		return mailproto.EndpointConfig{}, dto, apperr.New(apperr.CodeInvalidInput, "此账户为本地归档容器，不支持 IMAP 或 SMTP 网络连接")
	}
	if dto.Protocol == "jmap" {
		return mailproto.EndpointConfig{}, dto, apperr.New(apperr.CodeInvalidInput, "此邮箱使用 JMAP，不支持 IMAP 或 SMTP 直连")
	}
	var route *sysproxy.Route
	var p config.AccountProxy
	if draft == nil {
		route, err = routeForContext(ctx, db, dto.ID)
		if err == nil {
			p = route.Proxy
			if p.Mode == config.ProxyModeCustom && p.Username != "" && p.Password == "" && vault != nil {
				if pwd, ok := vault.Get(VaultProxyPassKey(dto.ID)); ok && pwd != "" {
					p.Password = pwd
					p.HasPassword = true
				}
			}
		}
	} else {
		p, err = ResolveDraftProxy(db, vault, dto.ID, draft)
	}
	if err != nil {
		return mailproto.EndpointConfig{}, dto, err
	}
	cfg := mailproto.EndpointConfig{
		Proxy:           p,
		Route:           route,
		Provider:        dto.Provider,
		Email:           dto.Email,
		Username:        dto.Username,
		AuthMode:        dto.AuthMode,
		ImapHost:        dto.Imap.Host,
		ImapPort:        dto.Imap.Port,
		ImapSecurity:    dto.Imap.Security,
		SmtpHost:        dto.Smtp.Host,
		SmtpPort:        dto.Smtp.Port,
		SmtpSecurity:    dto.Smtp.Security,
		CertFingerprint: dto.CertFingerprint,
	}
	if dto.AuthMode == "oauth" {
		probeCtx := sysproxy.WithAccountProxy(sysproxy.WithRoute(ctx, route), p)
		tok, err := tm.GetValidAccessToken(probeCtx, vault, dto.ID, dto.Provider, "")
		if err != nil {
			return mailproto.EndpointConfig{}, dto, err
		}
		cfg.Secret = tok
		return cfg, dto, nil
	}
	secret, ok := vault.Get(VaultImapPassKey(dto.ID))
	if !ok || strings.TrimSpace(secret) == "" {
		return mailproto.EndpointConfig{}, dto, apperr.New(apperr.CodeAuthExpired, "本地凭据盒未找到该邮箱授权码，请重新填写")
	}
	cfg.Secret = secret
	return cfg, dto, nil
}
