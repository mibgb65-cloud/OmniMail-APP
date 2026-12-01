package mailproto

import (
	"bufio"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-smtp"

	"omnimail/internal/apperr"
	"omnimail/internal/sysproxy"
)

func TestGmailSMTPFallbackResolves587StartTLS(t *testing.T) {
	cfg := EndpointConfig{Provider: "gmail", SmtpPort: 465, SmtpSecurity: "SSL/TLS"}
	var tried []int
	fake := new(smtp.Client)
	client, resolved, blocked, err := connectSMTPWithGmailFallback(context.Background(), cfg,
		func(_ context.Context, attempt EndpointConfig) (*smtp.Client, error) {
			tried = append(tried, attempt.SmtpPort)
			if attempt.SmtpPort == 465 {
				return nil, io.EOF
			}
			if attempt.SmtpSecurity != "STARTTLS" {
				t.Error("587 必须使用 STARTTLS")
			}
			return fake, nil
		})
	if client != fake || blocked || err != nil || !reflect.DeepEqual(tried, []int{465, 587}) {
		t.Fatalf("回退未完成：%v，%v", tried, err)
	}
	report := smtpProbeReport(cfg, resolved, make([]ProbeStepResult, 4), 2, 0, blocked, err)
	if !report.OK || !report.Steps[3].OK || report.ResolvedSMTPPort != 587 || report.ResolvedSMTPSecurity != "STARTTLS" {
		t.Fatalf("未回填已验证的备用 SMTP 通道：%+v", report)
	}
}

func TestGmailSMTPDoesNotFallbackOnCredentialsOrUnreachableProxy(t *testing.T) {
	for _, original := range []error{
		&smtp.SMTPError{Code: 535, Message: "unexpected EOF"},
		apperr.Wrap(apperr.CodeProxyUnreachable, "代理不可达", io.EOF),
		errTLSFingerprintMismatch,
	} {
		_, _, blocked, err := connectSMTPWithGmailFallback(context.Background(),
			EndpointConfig{Provider: "gmail", SmtpPort: 465},
			func(_ context.Context, cfg EndpointConfig) (*smtp.Client, error) {
				if cfg.SmtpPort != 465 {
					t.Fatal("非端口网络故障不应回退")
				}
				return nil, original
			})
		if blocked || !errors.Is(err, original) {
			t.Fatalf("未保留错误：%v", err)
		}
	}
}

func TestStrictProxyDoesNotResolveUnknownMailDomainWithSystemDNS(t *testing.T) {
	previousPolicy, previousLookup := sysproxy.GetActiveProxyPolicy(), lookupMXFn
	t.Cleanup(func() {
		sysproxy.SetActiveProxyPolicy(previousPolicy)
		lookupMXFn = previousLookup
	})
	sysproxy.SetActiveProxyPolicy(sysproxy.ProxyPolicy{Mode: "custom", Protocol: "http", Address: "localhost:7890"})
	lookupMXFn = func(string) ([]*net.MX, error) {
		t.Fatal("严格代理模式禁止用系统 DNS 查找未知邮箱域")
		return nil, nil
	}
	provider := ResolveProviderByEmail("user@example.test")
	if provider.DefaultImapHost != "imap.example.test" || provider.DefaultSmtpHost != "smtp.example.test" {
		t.Fatal("严格模式应提供可编辑的预填主机")
	}
}

func TestGmailSMTPRealStartTLSOverCustomProxyAfter465EOF(t *testing.T) {
	// 复用 httptest 的证书夹具，不联网；代理分别模拟 465 建隧道后断开及 587 STARTTLS。
	fixture := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	cert := fixture.TLS.Certificates[0]
	fingerprint := sha256.Sum256(cert.Certificate[0])
	fixture.Close()

	tried := make(chan string, 2)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tried <- r.Host
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection established\r\n\r\n")
		if strings.HasSuffix(r.Host, ":587") {
			serveSMTPStartTLSFixture(t, conn, cert)
		}
	}))
	defer proxy.Close()
	u, _ := url.Parse(proxy.URL)
	previous := sysproxy.GetActiveProxyPolicy()
	t.Cleanup(func() { sysproxy.SetActiveProxyPolicy(previous) })
	sysproxy.SetActiveProxyPolicy(sysproxy.ProxyPolicy{Mode: "custom", Protocol: "http", Address: u.Host})
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cfg := EndpointConfig{Provider: "gmail", Email: "fixture@example.test", Secret: "fixture-only",
		SmtpHost: "smtp.example.test", SmtpPort: 465, SmtpSecurity: "SSL/TLS", CertFingerprint: hex.EncodeToString(fingerprint[:])}
	report := probeSMTP(ctx, cfg, make([]ProbeStepResult, 4), 1)
	if !report.OK || report.ResolvedSMTPPort != 587 || report.ResolvedSMTPSecurity != "STARTTLS" {
		t.Fatalf("STARTTLS 回退失败：%+v", report)
	}
	if len(tried) != 2 || <-tried != "smtp.example.test:465" || <-tried != "smtp.example.test:587" {
		t.Fatal("没有按 465 → 587 顺序通过同一代理探测")
	}
}

func serveSMTPStartTLSFixture(t *testing.T, conn net.Conn, cert tls.Certificate) {
	t.Helper()
	_, _ = io.WriteString(conn, "220 fixture ESMTP\r\n")
	reader := bufio.NewReader(conn)
	if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, "EHLO ") {
		t.Error("TLS 前缺少 EHLO")
		return
	}
	_, _ = io.WriteString(conn, "250-fixture\r\n250 STARTTLS\r\n")
	if line, err := reader.ReadString('\n'); err != nil || line != "STARTTLS\r\n" {
		t.Error("未尝试 STARTTLS")
		return
	}
	_, _ = io.WriteString(conn, "220 Start TLS\r\n")
	secure := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	reader = bufio.NewReader(secure)
	for _, cmd := range []struct{ prefix, reply string }{
		{"EHLO ", "250-fixture\r\n250 AUTH PLAIN\r\n"},
		{"AUTH PLAIN ", "235 authenticated\r\n"},
		{"NOOP", "250 OK\r\n"},
	} {
		if line, err := reader.ReadString('\n'); err != nil || !strings.HasPrefix(line, cmd.prefix) {
			t.Errorf("TLS 后缺少命令 %s: %v", cmd.prefix, err)
			return
		}
		_, _ = io.WriteString(secure, cmd.reply)
	}
}
