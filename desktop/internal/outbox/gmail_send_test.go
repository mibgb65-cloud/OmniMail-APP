package outbox

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-smtp"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

func TestGmailProbeAndDeliveryRefreshOnce(t *testing.T) {
	var sends atomic.Int32
	const raw = "To: a@example.test\r\nSubject: 测试\r\n\r\n内容"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Path != "/gmail/v1/users/me/profile" || r.Header.Get("Authorization") != "Bearer first-token" {
				t.Error("Gmail profile 探测没有使用 OAuth")
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodPost:
			attempt := sends.Add(1)
			wantToken := "Bearer first-token"
			if attempt == 2 {
				wantToken = "Bearer refreshed-token"
			}
			mime, err := io.ReadAll(r.Body)
			if err != nil || string(mime) != "Bcc: <hidden@example.test>\r\n"+raw ||
				r.Header.Get("Content-Type") != "message/rfc822" || r.Header.Get("Authorization") != wantToken ||
				r.URL.Query().Get("uploadType") != "media" || r.ContentLength != int64(len(mime)) {
				t.Error("Gmail HTTPS 请求的 MIME、密送、令牌或上传类型不正确")
			}
			if attempt == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			t.Error("意外的 Gmail 请求")
		}
	}))
	defer server.Close()
	ctx := context.Background()
	err := gmailAPIRequest(ctx, server.Client(), http.MethodGet, server.URL+"/gmail/v1/users/me/profile", "first-token", nil)
	if err != nil {
		t.Fatal(err)
	}
	refreshes := 0
	err = deliverGmailWithClient(ctx, server.Client(), server.URL+"/upload/gmail/v1/users/me/messages/send?uploadType=media",
		"first-token", []byte(raw), []mailproto.EmailAddress{{Email: "hidden@example.test"}}, func(rejected string) (string, error) {
			refreshes++
			if rejected != "first-token" {
				t.Error("没有将已失效的令牌传给刷新逻辑")
			}
			return "refreshed-token", nil
		})
	if err != nil || refreshes != 1 || sends.Load() != 2 {
		t.Fatalf("发信没有按预期仅刷新一次：%d/%d %v", refreshes, sends.Load(), err)
	}
}

func TestGmailDeliveryPermanentAndRetryableResponses(t *testing.T) {
	for _, tc := range []struct {
		status    int
		permanent bool
		refreshes int
		code      string
	}{
		{401, true, 1, apperr.CodeAuthExpired},
		{403, true, 0, apperr.CodeAuthExpired},
		{413, true, 0, apperr.CodeInvalidInput},
		{429, true, 0, apperr.CodeInvalidInput},
		{503, false, 0, apperr.CodeConnFailed},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
		}))
		refreshed := 0
		err := deliverGmailWithClient(context.Background(), server.Client(), server.URL, "old-token", []byte("fixture"), nil,
			func(string) (string, error) { refreshed++; return "new-token", nil })
		server.Close()
		if refreshed != tc.refreshes || isPermanentSendError(err) != tc.permanent || apperr.CodeOf(err) != tc.code {
			t.Errorf("HTTP %d：刷新 %d，错误 %v", tc.status, refreshed, err)
		}
	}
}

func TestGmailDeliveryDoesNotRetryAfterUploadWithoutResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer server.Close()
	err := deliverGmailWithClient(context.Background(), server.Client(), server.URL, "access-token",
		[]byte("fixture"), nil, func(string) (string, error) {
			t.Fatal("响应丢失时不能刷新重发")
			return "", nil
		})
	if apperr.CodeOf(err) != apperr.CodeDeliveryUnconfirmed || !isPermanentSendError(err) {
		t.Fatal("上传后响应丢失不能自动重发", err)
	}
}

func TestGmailSMTPDoesNotRetryAfterDataWithoutResponse(t *testing.T) {
	rawClient, server := net.Pipe()
	defer rawClient.Close()
	client := smtp.NewClient(rawClient)
	client.CommandTimeout, client.SubmissionTimeout = time.Second, time.Second
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		_ = server.SetDeadline(time.Now().Add(time.Second))
		reader := bufio.NewReader(server)
		for _, reply := range []string{"220 fixture ESMTP\r\n", "250 fixture\r\n", "250 sender ok\r\n",
			"250 recipient ok\r\n", "354 send data\r\n"} {
			_, _ = io.WriteString(server, reply)
			if _, err := reader.ReadString('\n'); err != nil {
				return
			}
		}
		for {
			line, err := reader.ReadString('\n')
			if err != nil || line == ".\r\n" {
				return // 模拟服务端收齐 DATA 后断开而未返回 250。
			}
		}
	}()
	raw := "Subject: fixture\r\n\r\nbody\r\n"
	err := submitSMTPMessage(client, "sender@example.test", []string{"receiver@example.test"},
		mimePayload{reader: strings.NewReader(raw), size: int64(len(raw))}, &sendProgress{}, gmailDeliveryUnconfirmed())
	rawClient.Close()
	<-done
	if apperr.CodeOf(err) != apperr.CodeDeliveryUnconfirmed || !isPermanentSendError(err) {
		t.Fatal("DATA 后响应丢失不能自动重发或降级", err)
	}
}
