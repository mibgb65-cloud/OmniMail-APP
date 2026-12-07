package diagnostics

import (
	"context"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

func accountProxyHint(p config.AccountProxy) string {
	if p.IsDedicated() {
		return "账户专用代理（严格阻断回退）：" + security.RedactSensitive(p.Address)
	}
	if p.IsDirect() {
		return "账户强制直连（绕过全局代理）"
	}
	return connectionProxyHint()
}

func connectionProxyHint() string {
	policy := sysproxy.GetActiveProxyPolicy()
	switch policy.Mode {
	case "off":
		return "强制直连"
	case "custom":
		if policy.Address == "" {
			return "自定义代理配置无效，外部连接已阻止"
		}
		return "自定义代理（严格模式）：" + security.RedactSensitive(policy.Address)
	default:
		if detected, enabled := sysproxy.InspectSystemProxy(); enabled {
			return "跟随系统代理，检测到：" + detected
		}
		return "跟随系统代理，未检测到代理"
	}
}

func probeAccountEndpoint(
	ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager,
	dto accounts.EmailAccountDTO, ep mailproto.EndpointConfig,
) mailproto.ConnectionTestReport {
	ctx = sysproxy.WithAccountProxy(sysproxy.WithRoute(ctx, ep.Route), ep.Proxy)
	switch dto.SendMode {
	case accounts.SendGmailAPI:
		return mailproto.TestConnectionWithSendProbe(ctx, ep, "Gmail API · HTTPS 443", func(c context.Context) error {
			return outbox.ProbeGmailAPI(c, ep.Secret)
		})
	case accounts.SendGraph:
		return mailproto.TestConnectionWithSendProbe(ctx, ep, "Microsoft Graph · HTTPS 443", func(c context.Context) error {
			token, err := tm.GetOutlookGraphToken(c, sess.Vault, dto.ID, "")
			if err != nil {
				return err
			}
			return outbox.ProbeGraphAPI(c, token)
		})
	default:
		return mailproto.TestConnection(ctx, ep)
	}
}
