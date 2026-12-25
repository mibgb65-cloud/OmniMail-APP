package syncer

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

var transientConnectBackoffs = []time.Duration{
	1500 * time.Millisecond,
	3000 * time.Millisecond,
}

func isTransientConnectError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if apperr.CodeOf(err) == apperr.CodeAuthExpired {
		return false
	}
	low := strings.ToLower(err.Error())
	for _, kw := range []string{
		"authenticationfailed",
		"authenticate failed",
		"invalid credentials",
		"login failed",
		"auth failed",
		"bad credentials",
		"username or password",
	} {
		if strings.Contains(low, kw) {
			return false
		}
	}
	return isConnectionLevelError(err)
}

func classifyConnectStatus(err error) string {
	if apperr.CodeOf(err) == apperr.CodeAuthExpired {
		return "auth-expired"
	}
	low := strings.ToLower(err.Error())
	for _, kw := range []string{
		"authenticationfailed",
		"invalid credentials",
		"bad credentials",
	} {
		if strings.Contains(low, kw) {
			return "auth-expired"
		}
	}
	return "error"
}

var syncCodeReasons = map[string]string{
	apperr.CodeProxyUnreachable: "代理无法连接",
	apperr.CodeDiskFull:         "磁盘空间不足",
	apperr.CodeAuthExpired:      "授权已过期，请重新登录",
	apperr.CodeCertUntrusted:    "服务器证书不受信任",
	apperr.CodeNetworkOffline:   "当前网络不可用",
}

// FriendlySyncReason 将同步错误转为面向用户的中文摘要，避免透传底层协议或网络原文。
func FriendlySyncReason(err error) string {
	return friendlySyncReason(err)
}

func friendlySyncReason(err error) string {
	if err == nil {
		return ""
	}
	if msg := syncCodeReasons[apperr.CodeOf(err)]; msg != "" {
		return msg
	}
	low := strings.ToLower(err.Error())
	switch {
	case strings.Contains(low, "no space left"), strings.Contains(low, "disk full"), strings.Contains(low, "磁盘空间不足"):
		return "磁盘空间不足"
	case strings.Contains(low, "timeout"), strings.Contains(low, "timed out"), strings.Contains(low, "deadline exceeded"), strings.Contains(low, "超时"):
		return "连接超时"
	case strings.Contains(low, "eof"), strings.Contains(low, "connection reset"), strings.Contains(low, "broken pipe"), strings.Contains(low, "连接中断"):
		return "连接中断"
	case strings.Contains(low, "authenticationfailed"), strings.Contains(low, "授权已过期"):
		return "授权已过期，请重新登录"
	case strings.Contains(low, "invalid credentials"), strings.Contains(low, "bad credentials"), strings.Contains(low, "authenticate failed"):
		return "邮箱认证失败，请检查账号或授权码"
	case strings.Contains(low, "connection refused"), strings.Contains(low, "no such host"), strings.Contains(low, "无法连接"):
		return "无法连接服务器，请检查网络或代理"
	default:
		return "连接失败，请稍后重试"
	}
}

func formatStageLastError(stage string, err error) string {
	if err == nil {
		return ""
	}
	detail := friendlySyncReason(err)
	if utf8.RuneCountInString(detail) > 180 {
		runes := []rune(detail)
		detail = string(runes[:180]) + "…"
	}
	if stage == "" || strings.HasPrefix(detail, stage) {
		return detail
	}
	return fmt.Sprintf("%s：%s", stage, detail)
}

func connectWithTransientRetry(
	ctx context.Context,
	dial imapReconnectFunc,
	delays []time.Duration,
	jitterMax time.Duration,
) (*imapclient.Client, int, error) {
	if dial == nil {
		return nil, 0, errors.New("未配置 IMAP 连接器")
	}
	maxRetries := len(delays)
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if ctx != nil && ctx.Err() != nil {
			return nil, attempt, ctx.Err()
		}
		cli, err := dial()
		if err == nil {
			return cli, attempt, nil
		}
		lastErr = err
		if attempt >= maxRetries || !isTransientConnectError(err) {
			return nil, attempt + 1, lastErr
		}
		wait := delays[attempt]
		if jitterMax > 0 {
			wait += time.Duration(rand.Int64N(int64(jitterMax)))
		}
		if !sleepCtx(ctx, wait) {
			return nil, attempt + 1, ctx.Err()
		}
	}
	return nil, maxRetries + 1, lastErr
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx == nil || ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	if ctx == nil {
		<-t.C
		return true
	}
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func connectEndpointStageLabel(cfg mailproto.EndpointConfig) string {
	if cfg.ImapPort > 0 {
		return fmt.Sprintf("连接收件服务器失败（IMAP %d）", cfg.ImapPort)
	}
	return "连接收件服务器失败"
}
