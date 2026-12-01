package mailproto

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"time"

	"github.com/emersion/go-smtp"
	"omnimail/internal/apperr"
	"omnimail/internal/sysproxy"
)

// CanFallbackGmailSMTP 只用于 ConnectSMTP 的错误，不能用来判定已开始投递的请求。
func CanFallbackGmailSMTP(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || IsCertVerifyError(err) {
		return false
	}
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return sysproxy.IsProxyTargetBlocked(err)
	}
	var response *smtp.SMTPError
	if errors.As(err, &response) {
		return false
	}
	var netErr net.Error
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		(errors.As(err, &netErr) && netErr.Timeout()) || sysproxy.IsProxyTargetBlocked(err) ||
		isLikelyNetworkError(strings.ToLower(err.Error()))
}

func ConnectSMTPWithGmailFallback(ctx context.Context, cfg EndpointConfig) (*smtp.Client, EndpointConfig, bool, error) {
	return connectSMTPWithGmailFallback(ctx, cfg, ConnectSMTP)
}

func connectSMTPWithGmailFallback(ctx context.Context, cfg EndpointConfig,
	connect func(context.Context, EndpointConfig) (*smtp.Client, error),
) (*smtp.Client, EndpointConfig, bool, error) {
	try := func(endpoint EndpointConfig) (*smtp.Client, error) {
		if endpoint.Provider != "gmail" || (endpoint.SmtpPort != 465 && endpoint.SmtpPort != 587) {
			return connect(ctx, endpoint)
		}
		// 单个被丢弃的 SMTP 端口不能用完整条探测或发信的超时预算。
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return connect(attempt, endpoint)
	}
	client, err := try(cfg)
	if cfg.Provider != "gmail" || !CanFallbackGmailSMTP(err) || ctx.Err() != nil ||
		(cfg.SmtpPort != 465 && cfg.SmtpPort != 587) {
		return client, cfg, false, err
	}
	if cfg.SmtpPort == 587 {
		return client, cfg, true, err
	}
	alt := cfg
	alt.SmtpPort, alt.SmtpSecurity = 587, "STARTTLS"
	client, err = try(alt)
	return client, alt, CanFallbackGmailSMTP(err), err
}
