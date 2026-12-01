package otp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"omnimail/internal/config"
)

func TestClairicRequestAndDecisions(t *testing.T) {
	for _, tc := range []struct {
		name, source                 string
		conf, pNull                  float64
		verifies, wrapped, wrongSpan bool
		status                       int
	}{
		{name: "wrapped", source: "clairic", conf: .999, pNull: .01, verifies: true, wrapped: true},
		{name: "direct", source: "clairic", conf: .99, pNull: .01, verifies: true},
		{name: "negative", conf: .99, pNull: .01},
		{name: "confidence", conf: .849, pNull: .01, verifies: true},
		{name: "p_null", conf: .99, pNull: .151, verifies: true},
		{name: "mostly_null", conf: .99, pNull: .9, verifies: true},
		{name: "bad_span", conf: .99, pNull: .01, verifies: true, wrongSpan: true},
		{name: "server_error", source: "local", status: 500},
		{name: "rate_limit", source: "local", status: 429},
		{name: "no_auth", status: 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload struct {
					Model, State string
					Fields       map[string]field
				}
				if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer sample-test-token" ||
					json.NewDecoder(r.Body).Decode(&payload) != nil {
					t.Error("请求方法、凭据或 JSON 不符")
				}
				textFields := 0
				for _, f := range payload.Fields {
					if f.Type == "text" {
						textFields++
					}
				}
				if payload.Model != "clairic" || textFields != 1 || len(payload.Fields) != 3 ||
					utf8.RuneCountInString(payload.State) != 2000 || strings.Contains(payload.State, "private-address") {
					t.Error("Clairic 结构或文本边界不符")
				}
				if tc.status != 0 {
					w.WriteHeader(tc.status)
					return
				}
				pos := strings.Index(payload.State, "482910")
				start := utf8.RuneCountInString(payload.State[:pos])
				if tc.wrongSpan {
					start = 0
				}
				answer := map[string]any{"answers": map[string]any{
					"is_verification_email": map[string]any{"value": tc.verifies, "confidence": .99},
					"verification_code":     map[string]any{"value": "482910", "p_null": tc.pNull, "confidence": tc.conf, "span": []int{start, start + 6}},
					"expires_minutes":       map[string]any{"value": 5},
				}}
				if tc.wrapped {
					answer = map[string]any{"success": true, "result": answer}
				}
				_ = json.NewEncoder(w).Encode(answer)
			}))
			defer srv.Close()
			cfg := config.OtpSettings{OtpExtractEnabled: true, OtpEngine: config.OtpEngineClairic, OtpCloudflareEndpoint: srv.URL}
			in := liveInput("设备验证", "您的验证码：482910，有效期 5 分钟。"+strings.Repeat("附加内容", 500))
			in.SenderEmail = "private-address@example.test"
			result, err := Extract(context.Background(), cfg, "sample-test-token", in)
			if tc.source == "" {
				if result != nil || (tc.status == 401) != (err != nil) {
					t.Fatal("被拒绝的模型结果不得降级")
				}
			} else if err != nil || result == nil || result.Source != tc.source || result.ExpiresMinutes != 5 {
				t.Fatal("提取来源、错误或有效期不符")
			}
		})
	}
}

func TestClairicTimeoutFallsBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer srv.Close()
	cfg := config.OtpSettings{OtpExtractEnabled: true, OtpEngine: config.OtpEngineClairic, OtpCloudflareEndpoint: srv.URL}
	started := time.Now()
	result, err := Extract(context.Background(), cfg, "sample-test-token", liveInput("OTP", "Your OTP is 482910."))
	if err != nil || result == nil || result.Source != "local" || time.Since(started) > 2900*time.Millisecond {
		t.Fatal("云端硬超时未即时回退本地")
	}
}

func TestClairicDoesNotFollowGatewayRedirect(t *testing.T) {
	var attempts atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		attempts.Add(1)
	}))
	defer target.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	cfg := config.OtpSettings{OtpExtractEnabled: true, OtpEngine: config.OtpEngineClairic, OtpCloudflareEndpoint: srv.URL}
	otp, err := Extract(context.Background(), cfg, "sample-test-token", liveInput("OTP", "Your OTP is 482910."))
	if err == nil || otp != nil || attempts.Load() != 0 {
		t.Fatal("不能把验证码或令牌转发给重定向目标")
	}
}
