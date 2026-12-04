package outbox

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/sysproxy"
)

const outlookGraphSendURL = "https://graph.microsoft.com/v1.0/me/sendMail"
const maxGraphRequestBytes = 4 * 1024 * 1024

func ProbeGraphAPI(ctx context.Context, token string) error {
	client := sysproxy.NewHTTPClientForContext(ctx, 15*time.Second)
	defer client.CloseIdleConnections()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	// 元数据端点可验证 Graph 实际网络路径，不需要读取邮件或发送测试邮件。
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://graph.microsoft.com/v1.0/$metadata", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return apperr.New(apperr.CodeProxyUnreachable, "代理无法连接 Microsoft Graph")
	}
	if err != nil {
		return apperr.New(apperr.CodeConnFailed, "无法连接 Microsoft Graph")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return apperr.New(apperr.CodeConnFailed, "Microsoft Graph 未通过连通性校验")
	}
	return nil
}

func (s *Scheduler) deliverGraph(ctx context.Context, sess *profilemgr.Session, accountID string, raw []byte, bcc []mailproto.EmailAddress) error {
	token, err := s.tm.GetOutlookGraphToken(ctx, sess.Vault, accountID, "")
	if err != nil {
		return err
	}
	client := sysproxy.NewHTTPClientForContext(ctx, 45*time.Second)
	defer client.CloseIdleConnections()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	err = submitGraphMail(ctx, client, outlookGraphSendURL, token, raw, bcc)
	if apperr.CodeOf(err) != apperr.CodeAuthExpired {
		return err
	}
	// 401/403 明确未受理，可以刷新一次；超时或网关异常不能走这条路径。
	token, err = s.tm.GetOutlookGraphToken(ctx, sess.Vault, accountID, token)
	if err != nil {
		return err
	}
	return submitGraphMail(ctx, client, outlookGraphSendURL, token, raw, bcc)
}

// Graph 没有 SMTP 信封。只在 HTTPS 投递时加 Bcc，不改本地归档或 SMTP 使用的 MIME。
func graphBccHeader(raw []byte, bcc []mailproto.EmailAddress) (string, error) {
	header, err := httpsBccHeader(bcc)
	if err != nil {
		return "", err
	}
	if base64.StdEncoding.EncodedLen(len(header)+len(raw)) > maxGraphRequestBytes {
		return "", apperr.New(apperr.CodeInvalidInput, "邮件超过 Outlook Graph 发送大小上限，请减少附件或改用下载链接")
	}
	return header, nil
}

func httpsBccHeader(bcc []mailproto.EmailAddress) (string, error) {
	var header strings.Builder
	for i, recipient := range bcc {
		addr, err := mail.ParseAddress(recipient.Email)
		if err != nil || addr.Address != recipient.Email || len(recipient.Email) > 254 ||
			strings.ContainsAny(recipient.Email, "\r\n\x00") {
			return "", apperr.New(apperr.CodeInvalidInput, "密送邮件地址无效")
		}
		if i == 0 {
			header.WriteString("Bcc: ")
		} else {
			header.WriteString(",\r\n ")
		}
		header.WriteString(addr.String())
	}
	if header.Len() > 0 {
		header.WriteString("\r\n")
	}
	return header.String(), nil
}

func submitGraphMail(ctx context.Context, client *http.Client, endpoint, token string, raw []byte, bcc []mailproto.EmailAddress) error {
	header, err := graphBccHeader(raw, bcc)
	if err != nil {
		return err
	}
	body := base64.StdEncoding.EncodeToString(append([]byte(header), raw...))
	payload := &sizedGmailMIME{reader: strings.NewReader(body), size: int64(len(body))}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, payload)
	if err != nil {
		return apperr.New(apperr.CodeInternal, "无法创建 Outlook 发件请求")
	}
	req.ContentLength = payload.size
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		if !payload.started.Load() {
			if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
				return apperr.New(apperr.CodeProxyUnreachable, "代理无法连接 Microsoft Graph")
			}
			return apperr.New(apperr.CodeConnFailed, "无法连接 Microsoft Graph，将按发件箱策略重试")
		}
		return graphDeliveryUnconfirmed()
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusAccepted:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return apperr.New(apperr.CodeAuthExpired, "Outlook Graph 未授予发件权限，请重新授权并允许应用代你发送邮件")
	case http.StatusTooManyRequests:
		return apperr.New(apperr.CodeConnFailed, "Outlook 发件暂时限流，将稍后重试")
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge:
		return apperr.New(apperr.CodeInvalidInput, "Outlook Graph 拒绝了邮件格式或大小，请检查收件人和附件")
	default:
		return graphDeliveryUnconfirmed()
	}
}

func graphDeliveryUnconfirmed() error {
	// 请求超时或网关异常不等于未发送；不自动重试或换 SMTP，避免重复投递。
	return apperr.New(apperr.CodeDeliveryUnconfirmed, "无法确认 Outlook 是否已受理邮件。请先查看 Outlook「已发送」，再决定是否重试。")
}
