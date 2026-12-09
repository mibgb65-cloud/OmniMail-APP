package services

import (
	"context"
	"errors"
	"testing"

	"github.com/emersion/go-smtp"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
)

func TestOutlookProbeAllowsGraphOnlyAfterIMAPAndExplicitSMTPBlock(t *testing.T) {
	for _, tc := range []struct {
		name          string
		provider      string
		imapOK        bool
		primaryCode   string
		alternateErr  error
		wantAlt       bool
		wantSMTP      bool
		wantAlternate bool
	}{
		{"SMTP 回退成功", "outlook", true, apperr.CodeSMTPAuthDisabled, nil, false, true, true},
		{"首选节点明确关闭 SMTP", "outlook", true, apperr.CodeSMTPAuthDisabled, errors.New("timeout"), true, false, true},
		{"备用节点明确关闭 SMTP", "outlook", true, apperr.CodeConnFailed, &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 139}}, true, false, true},
		{"普通 SMTP 错误", "outlook", true, apperr.CodeConnFailed, &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 8}}, false, false, true},
		{"IMAP 未通过", "outlook", false, apperr.CodeAuthExpired, nil, false, false, false},
		{"其他服务商", "gmail", true, apperr.CodeConnFailed, nil, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := mailproto.EndpointConfig{SmtpHost: "smtp-mail.outlook.com"}
			report := mailproto.ConnectionTestReport{ErrorCode: tc.primaryCode, Steps: []mailproto.ProbeStepResult{
				{Stage: "dns", OK: true}, {Stage: "tls", OK: true}, {Stage: "imap", OK: tc.imapOK}, {Stage: "smtp"},
			}}
			alternate := false
			probe, smtpHost, canGraph := resolveOutlookOAuthProbe(oauth.CompletedOAuth{Provider: tc.provider}, cfg, report,
				func(_ context.Context, alt mailproto.EndpointConfig) error {
					alternate = true
					if alt.SmtpHost != "smtp.office365.com" {
						t.Error("备用探测必须使用 Microsoft 官方 SMTP 节点")
					}
					return tc.alternateErr
				})
			if probe.OK != tc.wantSMTP || canGraph != tc.wantAlt || alternate != tc.wantAlternate {
				t.Fatalf("SMTP=%v, Graph=%v, 探测备用=%v", probe.OK, canGraph, alternate)
			}
			if tc.wantSMTP && smtpHost != "smtp.office365.com" {
				t.Fatal("备用 SMTP 成功时应保存成功节点")
			}
		})
	}
}
