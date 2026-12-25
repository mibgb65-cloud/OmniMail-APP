package jmap

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

const (
	requestTimeout = 45 * time.Second
	maxRPCBytes    = 24 << 20
)

var errInvalidResponse = apperr.New(apperr.CodeConnFailed, "JMAP 服务器返回的数据格式无效")

func newHTTP(ctx context.Context, cfg Config) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = mailproto.BuildTLSConfig("", cfg.CertFingerprint)
	tr.ResponseHeaderTimeout = 15 * time.Second
	tr.MaxResponseHeaderBytes = 128 << 10
	return &http.Client{Transport: sysproxy.NewHTTPTransportForContext(ctx, tr), CheckRedirect: checkRedirect}
}

func parseEndpoint(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err == nil && len(raw) <= 4096 && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(u.Hostname(), "%\\") &&
		u.Fragment == "" && !strings.Contains(raw, "#") &&
		(u.Scheme == "https" || (u.Scheme == "http" && isLoopbackName(u.Hostname()))) {
		if p := u.Port(); p != "" {
			port, err := strconv.Atoi(p)
			if err != nil || port < 1 || port > 65535 {
				return nil, apperr.New(apperr.CodeInvalidInput, "JMAP 服务地址端口无效")
			}
		}
		return u, nil
	}
	return nil, apperr.New(apperr.CodeInvalidInput, "JMAP 服务地址必须使用 HTTPS，且不能包含账号密码")
}

func isLoopbackName(host string) bool {
	return strings.EqualFold(host, "localhost") || host == "127.0.0.1" || host == "::1"
}

func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && strings.EqualFold(a.Hostname(), b.Hostname()) && effectivePort(a) == effectivePort(b)
}

func effectivePort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	first := via[0]
	if len(via) > 5 {
		return http.ErrUseLastResponse
	}
	_, err := parseEndpoint(req.URL.String())
	if err != nil || (first.URL.Scheme == "https" && req.URL.Scheme != "https") ||
		(first.Header.Get("Authorization") != "" && !sameOrigin(first.URL, req.URL)) ||
		(first.Method != http.MethodGet && req.Method != first.Method) {
		return http.ErrUseLastResponse
	}
	req.Header.Del("Referer")
	return nil
}

func request(ctx context.Context, client *http.Client, method, endpoint, contentType, accept string, cfg *Config, body io.Reader) (*http.Response, error) {
	if _, err := parseEndpoint(endpoint); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, apperr.New(apperr.CodeInvalidInput, "JMAP 服务地址无效")
	}
	if cfg != nil {
		setAuth(req, *cfg)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", accept)
	res, err := client.Do(req)
	if err == nil {
		return res, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if errors.Is(err, context.Canceled) {
		return nil, context.Canceled
	}
	// URL 查询参数及对端错误详情可能包含凭据；不把原始 HTTP 错误写入诊断。
	if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
		return nil, apperr.New(apperr.CodeProxyUnreachable, "代理无法连接 JMAP 服务器")
	}
	if mailproto.IsCertVerifyError(err) {
		return nil, apperr.New(apperr.CodeCertUntrusted, "JMAP 服务器的 TLS 证书校验失败")
	}
	return nil, apperr.New(apperr.CodeConnFailed, "无法连接 JMAP 服务器，请检查网络、代理或服务地址设置")
}

func statusError(status int) error {
	if status >= 200 && status < 300 {
		return nil
	}
	if status == 401 || status == 403 {
		return apperr.New(apperr.CodeAuthExpired, "JMAP 身份验证失败，请核对令牌、密码及访问权限")
	}
	return apperr.New(apperr.CodeConnFailed, security.RedactSensitive("JMAP 服务器拒绝请求（HTTP "+strconv.Itoa(status)+"）"))
}

func decodeJSON(res *http.Response, limit int64, dst any) error {
	if err := statusError(res.StatusCode); err != nil {
		return err
	}
	reader := &io.LimitedReader{R: res.Body, N: limit + 1}
	dec := json.NewDecoder(reader)
	if err := dec.Decode(dst); err != nil {
		return errInvalidResponse
	}
	if err := dec.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) || reader.N <= 0 {
		return errInvalidResponse
	}
	return nil
}

func isContentType(res *http.Response, want string) bool {
	got, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	return err == nil && got == want
}
