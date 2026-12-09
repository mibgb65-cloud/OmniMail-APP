package mailproto

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

type ProbeStepResult struct {
	Stage      string `json:"stage"`
	Label      string `json:"label"`
	OK         bool   `json:"ok"`
	DurationMs int64  `json:"durationMs"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion,omitempty"`
}

type ConnectionTestReport struct {
	OK                   bool              `json:"ok"`
	ErrorCode            string            `json:"errorCode,omitempty"`
	Summary              string            `json:"summary"`
	UntrustedCertSHA256  string            `json:"untrustedCertSha256,omitempty"`
	DiscoveredMailboxes  int               `json:"discoveredMailboxes"`
	Steps                []ProbeStepResult `json:"steps"`
	ResolvedSMTPPort     int               `json:"resolvedSmtpPort,omitempty"`
	ResolvedSMTPSecurity string            `json:"resolvedSmtpSecurity,omitempty"`
	ResolvedSendMode     string            `json:"resolvedSendMode,omitempty"`
	SMTPNetworkBlocked   bool              `json:"smtpNetworkBlocked,omitempty"`
}

// TestConnection 执行无副作用的四阶段连接测试（DNS/TCP → TLS → IMAP → SMTP）。
func TestConnection(ctx context.Context, cfg EndpointConfig) ConnectionTestReport {
	return TestConnectionWithSendProbe(ctx, cfg, "", nil)
}

func TestConnectionWithSendProbe(ctx context.Context, cfg EndpointConfig, sendLabel string, sendProbe func(context.Context) error) ConnectionTestReport {
	ctx = sysproxy.WithAccountProxy(sysproxy.WithRoute(ctx, cfg.Route), cfg.Proxy)
	steps := []ProbeStepResult{
		{Stage: "dns", Label: "DNS 解析与端口连通"},
		{Stage: "tls", Label: "TLS 安全握手与证书"},
		{Stage: "imap", Label: "IMAP 收件认证与目录"},
		{Stage: "smtp", Label: "SMTP 发件认证校验"},
	}

	// SMTP 在第四步独立探测：发信端口被阻断不应阻止验证 IMAP 或尝试备用通道。
	t0 := time.Now()
	c1, route, err := dialTCPWithRoute(ctx, cfg.ImapHost, cfg.ImapPort)
	steps[0].DurationMs = time.Since(t0).Milliseconds()
	if err != nil {
		steps[0].Detail = probeRouteDetail(route, err)
		steps[0].Suggestion = "无法连接收件服务器，请检查网络、代理或端口（SSL 通常为 993，STARTTLS 为 143）"
		return ConnectionTestReport{ErrorCode: probeConnectionCode(err), Summary: steps[0].Suggestion, Steps: steps}
	}
	_ = c1.Close()
	steps[0].OK = true
	steps[0].Detail = fmt.Sprintf("IMAP(%s:%d) 可达（%s）", cfg.ImapHost, cfg.ImapPort, route)

	// Step 2: TLS Handshake check on IMAP SSL/TLS (STARTTLS verified during protocol handshake)
	t1 := time.Now()
	if cfg.ImapSecurity == "" || cfg.ImapSecurity == "SSL/TLS" {
		rawConn, tlsRoute, dialErr := dialTCPWithRoute(ctx, cfg.ImapHost, cfg.ImapPort)
		if dialErr != nil {
			steps[1].DurationMs = time.Since(t1).Milliseconds()
			steps[1].Detail = probeRouteDetail(tlsRoute, dialErr)
			return ConnectionTestReport{ErrorCode: probeConnectionCode(dialErr), Summary: "建立 TLS 通道前连接中断", Steps: steps}
		}
		tConn := tls.Client(rawConn, BuildTLSConfig(cfg.ImapHost, cfg.CertFingerprint))
		hsErr := tConn.HandshakeContext(ctx)
		_ = tConn.Close()
		steps[1].DurationMs = time.Since(t1).Milliseconds()
		if hsErr != nil {
			steps[1].Detail = probeRouteDetail(tlsRoute, hsErr)
			if IsCertVerifyError(hsErr) && cfg.CertFingerprint == "" {
				fp := ProbeUntrustedFingerprint(ctx, cfg.ImapHost, cfg.ImapPort)
				steps[1].Suggestion = "服务器使用自签名或不受信任证书，如确认内网可信可勾选固定此证书指纹"
				return ConnectionTestReport{
					ErrorCode: apperr.CodeCertUntrusted, Summary: steps[1].Suggestion,
					UntrustedCertSHA256: fp, Steps: steps,
				}
			}
			steps[1].Suggestion = "TLS 握手失败：请检查加密方式（SSL/TLS 与 STARTTLS）是否与端口匹配"
			return ConnectionTestReport{ErrorCode: apperr.CodeConnFailed, Summary: steps[1].Suggestion, Steps: steps}
		}
		steps[1].OK = true
		steps[1].Detail = "TLS 1.2+ 证书链与主机名校验通过"
	} else {
		steps[1].OK = true
		steps[1].Detail = fmt.Sprintf("采用 %s 模式，将在协议握手阶段升级校验", cfg.ImapSecurity)
	}

	// Step 3: IMAP Login + NetEase ID + LIST
	t2 := time.Now()
	imapCli, err := ConnectIMAP(ctx, cfg, nil)
	if err != nil {
		steps[2].DurationMs = time.Since(t2).Milliseconds()
		steps[2].Detail = imapProbeErrorDetail(err, cfg)
		if IsCertVerifyError(err) && cfg.CertFingerprint == "" {
			fp := ProbeUntrustedFingerprint(ctx, cfg.ImapHost, cfg.ImapPort)
			return ConnectionTestReport{ErrorCode: apperr.CodeCertUntrusted, Summary: "STARTTLS 证书不受信任", UntrustedCertSHA256: fp, Steps: steps}
		}
		code, advice := ClassifyIMAPProbeError(cfg.Provider, cfg.AuthMode, err)
		steps[2].Suggestion = advice
		return ConnectionTestReport{ErrorCode: code, Summary: steps[2].Suggestion, Steps: steps}
	}
	mboxes, listErr := imapCli.List("", "*", &imap.ListOptions{ReturnStatus: nil}).Collect()
	_ = imapCli.Logout().Wait()
	_ = imapCli.Close()
	steps[2].DurationMs = time.Since(t2).Milliseconds()
	if listErr != nil {
		steps[2].Detail = imapProbeErrorDetail(&imapCommandFailure{command: "LIST", cause: listErr}, cfg)
		steps[2].Suggestion = "IMAP 登录成功但读取邮箱目录被拒绝，请检查网页端是否开启了完整 IMAP 权限"
		return ConnectionTestReport{ErrorCode: apperr.CodeConnFailed, Summary: steps[2].Suggestion, Steps: steps}
	}
	steps[2].OK = true
	steps[2].Detail = fmt.Sprintf("IMAP 认证成功，识别到 %d 个远端文件夹", len(mboxes))

	if cfg.ReceiveOnly {
		return ConnectionTestReport{OK: true, Summary: "收件通道验证通过（仅收件）", Steps: steps[:3], DiscoveredMailboxes: len(mboxes)}
	}
	if sendProbe != nil {
		now := time.Now()
		err := sendProbe(ctx)
		steps[3].Label, steps[3].DurationMs = sendLabel, time.Since(now).Milliseconds()
		steps[3].OK = err == nil
		summary, code := "收件和发件通道均验证通过", ""
		steps[3].Detail = sendLabel + " 验证通过"
		if err != nil {
			code, summary = apperr.CodeOf(err), security.RedactSensitive(err.Error())
			steps[3].Detail = summary
		}
		return ConnectionTestReport{OK: err == nil, ErrorCode: code, Summary: summary, Steps: steps, DiscoveredMailboxes: len(mboxes)}
	}
	return probeSMTP(ctx, cfg, steps, len(mboxes))
}

func probeSMTP(ctx context.Context, cfg EndpointConfig, steps []ProbeStepResult, count int) ConnectionTestReport {
	t3 := time.Now()
	smtpCli, resolved, blocked, err := ConnectSMTPWithGmailFallback(ctx, cfg)
	if err == nil {
		err = smtpCli.Noop()
		_ = smtpCli.Close()
	}
	return smtpProbeReport(cfg, resolved, steps, count, time.Since(t3), blocked, err)
}

func smtpProbeReport(cfg, resolved EndpointConfig, steps []ProbeStepResult, count int, elapsed time.Duration, blocked bool, err error) ConnectionTestReport {
	steps[3].DurationMs = elapsed.Milliseconds()
	report := ConnectionTestReport{Steps: steps, DiscoveredMailboxes: count}
	if err != nil {
		steps[3].Detail = security.RedactSensitive(err.Error())
		steps[3].Suggestion = smtpAuthAdvice(cfg.Provider, cfg.AuthMode, err)
		report.ErrorCode = probeConnectionCode(err)
		if cfg.Provider == "outlook" && cfg.AuthMode == "oauth" && IsOutlookSMTPAuthDisabled(err) {
			report.ErrorCode = apperr.CodeSMTPAuthDisabled
		}
		report.Summary, report.SMTPNetworkBlocked = steps[3].Suggestion, blocked
		return report
	}
	steps[3].OK = true
	steps[3].Detail = "SMTP 发件通道认证与心跳检测通过"
	if resolved.SmtpPort != cfg.SmtpPort {
		report.ResolvedSMTPPort, report.ResolvedSMTPSecurity = resolved.SmtpPort, resolved.SmtpSecurity
		steps[3].Detail = "465 端口受限，已自动切换为 587 STARTTLS 发信通道"
	}
	report.OK, report.Summary = true, "四阶段协议探测全部通过"
	return report
}
