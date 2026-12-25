package jmap

import (
	"context"
	"net/http"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

type ProbeResult struct {
	mailproto.ConnectionTestReport
	AccountID string
	CanSend   bool
}

func TestConnection(ctx context.Context, cfg Config) ProbeResult {
	steps := []mailproto.ProbeStepResult{
		{Stage: "discovery", Label: "查找服务地址"},
		{Stage: "tls_auth", Label: "加密连接与身份验证"},
		{Stage: "capabilities", Label: "收发件功能"},
		{Stage: "push", Label: "实时新邮件通知"},
	}
	result := ProbeResult{ConnectionTestReport: mailproto.ConnectionTestReport{Steps: steps}}
	fail := func(i int, t time.Time, err error, suggestion string) ProbeResult {
		steps[i].DurationMs = time.Since(t).Milliseconds()
		steps[i].Detail, steps[i].Suggestion = apperr.MessageOf(err, "连接检查未通过，请检查服务器地址和网络设置"), suggestion
		result.ErrorCode = apperr.CodeOf(err)
		if result.ErrorCode == "" {
			result.ErrorCode = apperr.CodeConnFailed
		}
		result.Summary = suggestion
		return result
	}
	t := time.Now()
	if err := ValidateConfig(cfg); err != nil {
		return fail(0, t, err, "请检查邮箱地址、服务地址及登录方式")
	}
	httpClient := newHTTP(ctx, cfg)
	defer httpClient.CloseIdleConnections()
	return testConnection(ctx, cfg, httpClient, result, fail)
}

func testConnection(ctx context.Context, cfg Config, httpClient *http.Client, result ProbeResult, fail func(int, time.Time, error, string) ProbeResult) ProbeResult {
	steps := result.Steps
	ok := func(i int, t time.Time, detail string) {
		steps[i].OK, steps[i].DurationMs, steps[i].Detail = true, time.Since(t).Milliseconds(), detail
	}
	t := time.Now()
	endpoint, err := DiscoverSessionURL(ctx, httpClient, cfg.Email, cfg.SessionURL)
	if err != nil {
		return fail(0, t, err, "请核对邮箱域名，或手动填写 JMAP 服务地址")
	}
	ok(0, t, "已找到服务地址")
	t = time.Now()
	session, origin, err := fetchSession(ctx, httpClient, endpoint, cfg)
	if err != nil && apperr.CodeOf(err) != apperr.CodeJMAPCapabilityMissing {
		return fail(1, t, err, "请核对令牌、密码或服务器证书")
	}
	ok(1, t, "身份验证通过")
	t = time.Now()
	if err != nil {
		return fail(2, t, err, "请确认服务器已启用邮件读取功能")
	}
	client := &Client{http: httpClient, config: cfg, Session: session, origin: origin}
	mailboxes, err := client.DiscoverMailboxes(ctx)
	if err != nil {
		return fail(2, t, err, "无法读取邮箱文件夹，请检查 JMAP 访问权限")
	}
	result.AccountID = client.AccountID()
	result.CanSend = client.CanSubmit() && client.AccountID() == client.SubmissionAccountID()
	result.DiscoveredMailboxes = len(mailboxes.List)
	capabilityDetail := "收件和发件功能均可用"
	if !result.CanSend {
		capabilityDetail = "收件可用；服务器未提供发件功能，此邮箱只能收件"
	}
	ok(2, t, capabilityDetail)
	t = time.Now()
	pushCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	res, err := client.openEventSource(pushCtx)
	if err == nil {
		res.Body.Close()
		ok(3, t, "实时推送可用")
	} else if apperr.CodeOf(err) == apperr.CodeAuthExpired {
		return fail(3, t, err, "请检查 JMAP 实时推送权限")
	} else {
		ok(3, t, "实时推送暂不可用，将改用定时检查")
	}
	result.OK, result.Summary = true, "JMAP 连接验证通过"
	return result
}
