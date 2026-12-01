package services

import (
	"context"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestGmailOAuthHTTPSFallbackRequiresIMAPAndPersistsChannel(t *testing.T) {
	report := mailproto.ConnectionTestReport{
		ErrorCode: apperr.CodeConnFailed,
		Steps:     []mailproto.ProbeStepResult{{OK: true}, {OK: true}, {Stage: "imap"}, {Stage: "smtp"}},
	}
	probes := 0
	probeAPI := func(_ context.Context, token string) error {
		probes++
		if token != "test-access" {
			t.Error("未使用本次 Gmail 授权")
		}
		return nil
	}
	for _, tc := range []struct{ imap, blocked, allowed bool }{
		{false, true, false}, {true, false, false}, {true, true, true},
	} {
		report.Steps[2].OK, report.SMTPNetworkBlocked = tc.imap, tc.blocked
		next := resolveGmailOAuthProbe(context.Background(), report, "test-access", probeAPI)
		if next.OK != tc.allowed {
			t.Fatal("不应跳过 IMAP 验证或认证失败", next)
		}
		if next.OK {
			report = next
		}
	}
	if probes != 1 || report.ErrorCode != "" || !report.Steps[3].OK || report.ResolvedSendMode != string(accounts.SendGmailAPI) {
		t.Fatal("Gmail 降级结果错误", report)
	}
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	req := accounts.ConnectRequest{Email: "g@gmail.test", Provider: "gmail", AuthMode: "oauth"}
	saved, _, err := accounts.UpsertOAuthAccount(db, nil, req, accounts.SendMode(report.ResolvedSendMode))
	if err != nil || saved.SendMode != accounts.SendGmailAPI {
		t.Fatal("Gmail OAuth 未按探测结果入库", err)
	}
}
