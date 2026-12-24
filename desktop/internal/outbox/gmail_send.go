package outbox

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/emersion/go-smtp"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/sysproxy"
)

const (
	gmailProfileURL = "https://gmail.googleapis.com/gmail/v1/users/me/profile"
	gmailSendURL    = "https://gmail.googleapis.com/upload/gmail/v1/users/me/messages/send?uploadType=media"
)

func (s *Scheduler) deliverGmailSMTP(ctx context.Context, sess *profilemgr.Session, job dueJobRow,
	ep mailproto.EndpointConfig, env EnvelopeMeta, raw mimePayload, progress *sendProgress,
) (string, error) {
	client, resolved, blocked, err := mailproto.ConnectSMTPWithGmailFallback(ctx, ep)
	if err == nil {
		defer client.Close()
		defer context.AfterFunc(ctx, func() { _ = client.Close() })()
		err = submitSMTPMessage(client, env.FromEmail, env.EnvelopeRecipients, raw, progress, gmailDeliveryUnconfirmed())
		if err == nil && resolved.SmtpPort != ep.SmtpPort {
			_, _ = sess.DB.Exec(`UPDATE accounts SET smtp_port=?, smtp_security=? WHERE id=? AND send_mode=? AND smtp_port=?`,
				resolved.SmtpPort, resolved.SmtpSecurity, job.accountID, accounts.SendSMTP, ep.SmtpPort)
		}
		return "SMTP", err
	}
	if !blocked || ep.AuthMode != "oauth" || ctx.Err() != nil {
		return "SMTP", err
	}
	// 此时尚未执行 SMTP MAIL FROM，可安全换到 HTTPS；不会对投递阶段的 EOF 进行通道降级。
	var buf bytes.Buffer
	if err := raw.copyTo(&buf, nil); err != nil {
		return "Gmail HTTPS API", apperr.New(apperr.CodeInvalidInput, "无法读取待发送的邮件内容")
	}
	if err := s.deliverGmailAPI(ctx, sess, job.accountID, buf.Bytes(), env.BccAddrs); err != nil {
		return "Gmail HTTPS API", err
	}
	_, _ = sess.DB.Exec(`UPDATE accounts SET send_mode=? WHERE id=? AND provider='gmail' AND auth_mode='oauth' AND send_mode=?`,
		accounts.SendGmailAPI, job.accountID, accounts.SendSMTP)
	return "Gmail HTTPS API", nil
}

func submitSMTPMessage(client *smtp.Client, from string, recipients []string, raw mimePayload, progress *sendProgress, unconfirmed error) error {
	if err := client.Mail(from, nil); err != nil {
		return err
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient, nil); err != nil {
			return err
		}
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	// DATA 已开始；失去最终响应时不能让出站队列再由另一通道投递。
	if err := progress.writeBody(body, raw); err != nil {
		return unconfirmed
	}
	if err := body.Close(); err != nil {
		var reply *smtp.SMTPError
		if !errors.As(err, &reply) {
			return unconfirmed
		}
		return err
	}
	return nil
}

func gmailDeliveryUnconfirmed() error {
	return apperr.New(apperr.CodeDeliveryUnconfirmed, "无法确认 Gmail 是否已接收邮件，请先查看 Gmail“已发送”，再决定是否重试")
}

func gmailHTTPClient(ctx context.Context) *http.Client {
	client := sysproxy.NewHTTPClientForContext(ctx, 20*time.Second)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client
}

func ProbeGmailAPI(ctx context.Context, accessToken string) error {
	client := gmailHTTPClient(ctx)
	defer client.CloseIdleConnections()
	err := gmailAPIRequest(ctx, client, http.MethodGet, gmailProfileURL, accessToken, nil)
	if apperr.CodeOf(err) == errGmailTokenRejected {
		return apperr.New(apperr.CodeAuthExpired, "Gmail 授权已失效，请重新授权")
	}
	return err
}

func (s *Scheduler) deliverGmailAPI(ctx context.Context, sess *profilemgr.Session, accountID string, raw []byte, bcc []mailproto.EmailAddress) error {
	token, err := s.tm.GetValidAccessToken(ctx, sess.Vault, accountID, "gmail", "")
	if err != nil {
		return err
	}
	client := gmailHTTPClient(ctx)
	defer client.CloseIdleConnections()
	return deliverGmailWithClient(ctx, client, gmailSendURL, token, raw, bcc, func(rejected string) (string, error) {
		return s.tm.RefreshRejectedGmailToken(ctx, sess.Vault, accountID, rejected)
	})
}

func deliverGmailWithClient(ctx context.Context, client *http.Client, endpoint, token string, raw []byte,
	bcc []mailproto.EmailAddress, refresh func(string) (string, error),
) error {
	// Gmail API 无 SMTP 信封；仅在上传副本加密送头，不改本地归档和 SMTP MIME。
	header, err := httpsBccHeader(bcc)
	if err != nil {
		return err
	}
	send := func(accessToken string) error {
		body := io.MultiReader(strings.NewReader(header), bytes.NewReader(raw))
		return gmailAPIRequest(ctx, client, http.MethodPost, endpoint, accessToken, &sizedGmailMIME{
			reader: body, size: int64(len(header) + len(raw)),
		})
	}
	err = send(token)
	if apperr.CodeOf(err) != errGmailTokenRejected {
		return err
	}
	token, err = refresh(token)
	if err != nil {
		return err
	}
	err = send(token)
	if apperr.CodeOf(err) == errGmailTokenRejected {
		return apperr.New(apperr.CodeAuthExpired, "Gmail 发件授权已失效，请重新授权")
	}
	return err
}

const errGmailTokenRejected = "ERR_GMAIL_TOKEN_REJECTED"

type sizedGmailMIME struct {
	reader  io.Reader
	size    int64
	started atomic.Bool
}

func (m *sizedGmailMIME) Read(p []byte) (int, error) {
	n, err := m.reader.Read(p)
	if n > 0 {
		m.started.Store(true)
	}
	return n, err
}

func gmailAPIRequest(ctx context.Context, client *http.Client, method, endpoint, token string, body io.Reader) error {
	if token == "" || len(token) > 16384 || strings.ContainsAny(token, " \r\n\t\x00") {
		return apperr.New(apperr.CodeAuthExpired, "Gmail 授权令牌无效，请重新授权")
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return apperr.New(apperr.CodeInternal, "无法创建 Gmail 发件请求")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	mime, _ := body.(*sizedGmailMIME)
	if mime != nil {
		req.Header.Set("Content-Type", "message/rfc822")
		req.ContentLength = mime.size
	}
	resp, err := client.Do(req)
	if err != nil {
		if mime != nil && mime.started.Load() {
			return gmailDeliveryUnconfirmed()
		}
		if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
			return apperr.New(apperr.CodeProxyUnreachable, "代理无法连接 Gmail 发件服务")
		}
		return apperr.New(apperr.CodeConnFailed, "无法连接 Gmail 发件服务，系统将自动重试")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 16<<10))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusUnauthorized:
		return apperr.New(errGmailTokenRejected, "Gmail 拒绝当前授权")
	case resp.StatusCode == http.StatusForbidden:
		return apperr.New(apperr.CodeAuthExpired, "Gmail 未授权发件或未启用发件服务，请检查 Google 授权配置")
	case resp.StatusCode >= 500:
		return apperr.New(apperr.CodeConnFailed, "Gmail 发件服务暂时不可用，系统将自动重试")
	default:
		return apperr.New(apperr.CodeInvalidInput, "Gmail 拒绝了此请求，请检查邮件格式、附件大小或服务额度")
	}
}
