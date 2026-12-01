package services

import (
	"context"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func createMailAccount(sess *profilemgr.Session, req accounts.ConnectRequest) (accounts.EmailAccountDTO, error) {
	if accounts.IsJMAPRequest(req) {
		return createJMAPAccount(sess, req)
	}
	if req.Protocol != "" && req.Protocol != "imap" {
		return accounts.EmailAccountDTO{}, invalidAccountProtocol()
	}
	if !req.SkipProbe {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		report := mailproto.TestConnection(ctx, buildEndpointFromConnect(req))
		cancel()
		if !report.OK {
			code := report.ErrorCode
			if code == "" {
				code = apperr.CodeConnFailed
			}
			return accounts.EmailAccountDTO{}, apperr.New(code, report.Summary)
		}
		if report.ResolvedSMTPPort != 0 {
			req.SmtpPort, req.SmtpSecurity = report.ResolvedSMTPPort, report.ResolvedSMTPSecurity
		}
	}
	return accounts.Create(sess.DB, sess.Vault, req)
}
