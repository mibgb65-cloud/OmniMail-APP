package musemail

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"omnimail/internal/apperr"
)

const (
	stageSession     = "session"
	stageAuthCheck   = "auth_check"
	stageHatchToken  = "hatch_token"
	stageWSDial      = "ws_dial"
	stageNoiseXX     = "noise_xx"
	stageMailboxGet  = "mailbox_get"
	stageThreadsList = "threads_list"
	stageThreadsGet  = "threads_get"
)

func errNotLoggedIn() error {
	return apperr.New(apperr.CodeMuseNotLoggedIn, "尚未检测到有效的 Muse 登录状态，请先在登录窗口完成登录")
}

func errAuthExpired() error {
	return errStageAuthExpired("", 0)
}

func errStageAuthExpired(_ string, statusCode int) error {
	msg := "Muse 登录已过期或失效，请重新打开登录窗口完成登录"
	if statusCode > 0 {
		msg = fmt.Sprintf("%s（HTTP %d）", msg, statusCode)
	}
	return apperr.New(apperr.CodeMuseAuthExpired, msg)
}

func errEmailNotEnabled() error {
	return apperr.New(apperr.CodeMuseNotEnabled, "当前 Meta Muse 账号尚未开通 @muse.ai 邮箱服务")
}

func errIdentityChanged() error {
	return apperr.New(apperr.CodeMuseIdentityChanged, "检测到登录的 @muse.ai 邮箱已变更，已清空当前内容，请重新验证确认")
}

func errGatewayTimeout() error {
	return errStageGatewayTimeout("")
}

func errStageGatewayTimeout(_ string) error {
	return apperr.New(apperr.CodeMuseGatewayTimeout, "连接 Muse Mail 服务超时，请检查网络后重试")
}

func errWebViewInitTimeout() error {
	return apperr.New(apperr.CodeMuseGatewayTimeout, "启动内置登录窗口超时，请稍后重试")
}

func errGatewayFailed(msg string) error {
	return errStageGatewayFailed("", msg)
}

func errStageGatewayFailed(_, msg string) error {
	if msg == "" {
		msg = "无法连接 Muse Mail 服务，请稍后重试"
	}
	return apperr.New(apperr.CodeMuseGatewayFailed, msg)
}

func errUnsupported(msg string) error {
	if msg == "" {
		msg = "当前环境不支持内置登录窗口或暂不支持此操作"
	}
	return apperr.New(apperr.CodeMuseUnsupported, msg)
}

func errCancelled() error {
	return apperr.New(apperr.CodeMuseCancelled, "已取消当前 Muse Mail 请求")
}

func classifyContextOrNetErr(err error) error {
	return classifyStageNetErr("", err)
}

func classifyStageNetErr(_ string, err error) error {
	if err == nil {
		return nil
	}
	if code := apperr.CodeOf(err); code != "" {
		return err
	}
	if errors.Is(err, context.Canceled) {
		return errCancelled()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errStageGatewayTimeout("")
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return errStageGatewayTimeout("")
	}
	reason := summarizeSanitizedNetReason(err)
	msg := "无法连接 Muse Mail 服务，请稍后重试"
	if reason != "" {
		msg = fmt.Sprintf("无法连接 Muse Mail 服务（%s），请稍后重试", reason)
	}
	return apperr.Wrap(apperr.CodeMuseGatewayFailed, msg, nil)
}

// summarizeSanitizedNetReason 返回面向用户的中文网络失败原因，绝不拼入原始 URL、查询参数、Cookie、Token 或响应体。
func summarizeSanitizedNetReason(err error) string {
	if err == nil {
		return ""
	}
	var certInvalid x509.CertificateInvalidError
	var unknownAuth x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	if errors.As(err, &certInvalid) || errors.As(err, &unknownAuth) || errors.As(err, &hostErr) {
		return "服务器证书校验失败"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "域名解析失败"
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return "连接意外中断"
	}
	low := strings.ToLower(err.Error())
	switch {
	case strings.Contains(low, "proxy_connect_status_"):
		return "代理连接被拒绝"
	case strings.Contains(low, "proxy_"):
		return "代理连接失败"
	case strings.Contains(low, "socks5_"):
		return "SOCKS5 代理连接失败"
	case strings.Contains(low, "tls_handshake") || strings.Contains(low, "tls:") || strings.Contains(low, "remote error:"):
		return "加密连接失败"
	case strings.Contains(low, "malformed http") || strings.Contains(low, "frame"):
		return "服务协议不匹配"
	case strings.Contains(low, "refused") || strings.Contains(low, "actively refused"):
		return "连接被拒绝"
	case strings.Contains(low, "reset") || strings.Contains(low, "forcibly closed") || strings.Contains(low, "aborted"):
		return "连接被中断"
	case strings.Contains(low, "unreachable"):
		return "网络不可达"
	case strings.Contains(low, "websocket") || strings.Contains(low, "status"):
		return "连接升级失败"
	default:
		var opErr *net.OpError
		if errors.As(err, &opErr) && opErr.Op != "" {
			return "网络连接异常"
		}
		return "网络通信异常"
	}
}

func sanitizeDiagnosticToken(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw) && b.Len() < 32; i++ {
		ch := raw[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-' || ch == '.' || ch == '/' {
			b.WriteByte(ch)
		}
	}
	return b.String()
}

func stageForRoute(routeName string) string {
	switch routeName {
	case routeMailboxGet:
		return stageMailboxGet
	case routeThreadsList:
		return stageThreadsList
	case routeThreadsGet:
		return stageThreadsGet
	default:
		return "gateway_rpc"
	}
}
