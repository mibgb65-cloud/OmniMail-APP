package mailproto

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"

	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

// ConnectSMTP 建立经过 TLS 校验与 SASL 认证（自动协商 PLAIN / LOGIN / XOAUTH2）的 SMTP 客户端。
func ConnectSMTP(ctx context.Context, cfg EndpointConfig) (*smtp.Client, error) {
	ctx = sysproxy.WithAccountProxy(sysproxy.WithRoute(ctx, cfg.Route), cfg.Proxy)
	rawConn, route, err := dialTCPWithRoute(ctx, cfg.SmtpHost, cfg.SmtpPort)
	connectError := func(err error) error {
		return fmt.Errorf("SMTP %s（%s）建立连接失败: %w", security.RedactSensitive(net.JoinHostPort(cfg.SmtpHost, strconv.Itoa(cfg.SmtpPort))), route, err)
	}
	if err != nil {
		return nil, connectError(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	conn := &smtpSetupConn{Conn: rawConn, deadline: deadline}
	_ = conn.SetDeadline(deadline)
	defer func() {
		conn.deadline = time.Time{}
		_ = conn.SetDeadline(time.Time{})
	}()
	rawConn = conn
	tlsCfg := BuildTLSConfig(cfg.SmtpHost, cfg.CertFingerprint)

	sec := strings.ToUpper(strings.TrimSpace(cfg.SmtpSecurity))
	if sec == "" {
		if cfg.SmtpPort == 587 || cfg.SmtpPort == 25 {
			sec = "STARTTLS"
		} else {
			sec = "SSL/TLS"
		}
	}

	var client *smtp.Client
	switch sec {
	case "SSL/TLS":
		tConn := tls.Client(rawConn, tlsCfg)
		if err := tConn.HandshakeContext(ctx); err != nil {
			_ = rawConn.Close()
			return nil, connectError(err)
		}
		client = smtp.NewClient(tConn)
	case "STARTTLS":
		c, err := smtp.NewClientStartTLS(rawConn, tlsCfg)
		_ = rawConn.SetDeadline(time.Time{})
		if err != nil {
			_ = rawConn.Close()
			return nil, connectError(err)
		}
		client = c
	default:
		client = smtp.NewClient(rawConn)
	}

	client.CommandTimeout = 20 * time.Second
	client.SubmissionTimeout = 60 * time.Second

	if sec != "STARTTLS" {
		if err := client.Hello("omnimail.local"); err != nil {
			_ = client.Close()
			return nil, connectError(err)
		}
	}

	user := cfg.LoginUser()
	secret := NormalizeAccountSecret(cfg.Provider, cfg.Email, cfg.Secret)
	authError := func(err error) error {
		return &smtpRedactedAuthError{err, limitProbeDetail(redactProbeCredentials(err.Error(), cfg))}
	}
	if cfg.AuthMode == "oauth" {
		xo := newXOAuth2ClientTracked(user, strings.TrimSpace(cfg.Secret))
		if err := client.Auth(xo); err != nil {
			_ = client.Close()
			if xo.challenge != "" {
				return nil, authError(fmt.Errorf("%w (challenge: %s)", err, xo.challenge))
			}
			return nil, authError(err)
		}
		return client, nil
	}

	if client.SupportsAuth(sasl.Plain) {
		err := client.Auth(sasl.NewPlainClient("", user, secret))
		if err == nil {
			return client, nil
		}
		if client.SupportsAuth(sasl.Login) {
			if loginErr := client.Auth(sasl.NewLoginClient(user, secret)); loginErr == nil {
				return client, nil
			}
		}
		_ = client.Close()
		return nil, authError(err)
	}
	if client.SupportsAuth(sasl.Login) {
		if err := client.Auth(sasl.NewLoginClient(user, secret)); err != nil {
			_ = client.Close()
			return nil, authError(err)
		}
		return client, nil
	}
	if err := client.Auth(sasl.NewPlainClient("", user, secret)); err != nil {
		_ = client.Close()
		return nil, authError(err)
	}
	return client, nil
}

type smtpRedactedAuthError struct {
	cause  error
	detail string
}

func (e *smtpRedactedAuthError) Error() string { return e.detail }
func (e *smtpRedactedAuthError) Unwrap() error { return e.cause }

// SMTP 库会重设各命令的期限，建连期间将其约束在当前尝试的总预算内。
type smtpSetupConn struct {
	net.Conn
	deadline time.Time
}

func (c *smtpSetupConn) SetDeadline(deadline time.Time) error {
	if !c.deadline.IsZero() && (deadline.IsZero() || c.deadline.Before(deadline)) {
		deadline = c.deadline
	}
	return c.Conn.SetDeadline(deadline)
}
