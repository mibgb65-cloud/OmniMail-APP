package otp

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/sysproxy"
)

const clairicTimeout = 2500 * time.Millisecond

var clairicHTTP = func() *http.Client {
	client := sysproxy.NewHTTPClient(clairicTimeout)
	// 网关不能通过重定向把令牌或邮件片段转发给其他服务。
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client
}()

type field struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions"`
	Integer      bool   `json:"integer,omitempty"`
}

type answer[T any] struct {
	Value      *T       `json:"value"`
	PNull      *float64 `json:"p_null"`
	Confidence float64  `json:"confidence"`
	Span       []int    `json:"span"`
}

type clairicResponse struct {
	Answers struct {
		Verification answer[bool]   `json:"is_verification_email"`
		Code         answer[string] `json:"verification_code"`
		Minutes      answer[int]    `json:"expires_minutes"`
	} `json:"answers"`
	Usage struct {
		Passes int `json:"passes"`
	} `json:"usage"`
	Truncated bool `json:"truncated"`
}

type clairicResult struct {
	code            string
	confidence      float64
	minutes, passes int
}

func requestClairic(ctx context.Context, endpoint, token, state string, contentStart int) (clairicResult, bool, error) {
	var result clairicResult
	failed := apperr.New(apperr.CodeOtpProviderFailed, "Clairic 请求失败，请检查网络、令牌权限和服务地址")
	ctx, cancel := context.WithTimeout(ctx, clairicTimeout)
	defer cancel()
	payload, _ := json.Marshal(map[string]any{
		"model": "clairic", "state": state,
		"fields": map[string]field{
			"is_verification_email": {"boolean", "True only if the recipient is given a one-time sign-in, signup or security verification code. False for receipts, orders, tracking, newsletters and password reset links without a code.", false},
			"verification_code":     {"text", "The exact span of the one-time verification code in Subject or Body. Null if no such code.", false},
			"expires_minutes":       {"number", "Explicit validity duration of this code in minutes. Null if not stated.", true},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return result, false, failed
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := clairicHTTP.Do(req)
	if err != nil {
		return result, true, failed
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, resp.StatusCode == 429 || resp.StatusCode >= 500, failed
	}
	const maxResponse = 64 << 10
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return result, true, failed
	}
	var envelope struct {
		Success *bool           `json:"success"`
		Result  json.RawMessage `json:"result"`
	}
	if len(raw) > maxResponse || json.Unmarshal(raw, &envelope) != nil {
		return result, false, failed
	}
	if envelope.Success != nil && !*envelope.Success {
		return result, false, failed
	}
	if len(envelope.Result) > 0 {
		raw = envelope.Result
	}
	var out clairicResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return result, false, failed
	}
	result.passes = out.Usage.Passes
	v, c := out.Answers.Verification, out.Answers.Code
	if out.Truncated || v.Value == nil || !*v.Value || v.Confidence < .75 || v.Confidence > 1 ||
		c.Value == nil || c.PNull == nil || *c.PNull < 0 || *c.PNull > .15 || c.Confidence < .85 || c.Confidence > 1 {
		return result, false, nil
	}
	if !verifiedSpan(state, contentStart, *c.Value, c.Span) {
		return result, false, nil
	}
	result.code, result.confidence = normalizeCode(*c.Value), c.Confidence
	// 模型可以推算数值，只有邮件实际标明的分钟数才作为原文有效期展示。
	result.minutes = backedModelMinutes(state[contentStart:], out.Answers.Minutes.Value)
	return result, false, nil
}

func verifiedSpan(state string, contentStart int, value string, span []int) bool {
	if len(span) != 2 || span[0] < 0 || span[0] >= span[1] || len(value) > 16 {
		return false
	}
	match := func(start, end int) bool {
		if start < contentStart || start >= end || end > len(state) || state[start:end] != value {
			return false
		}
		left, right := contentStart, len(state)
		if body := strings.Index(state[contentStart:], "\nBody: "); body >= 0 {
			body += contentStart
			if end <= body {
				right = body
			} else if start >= body+len("\nBody: ") {
				left = body + len("\nBody: ")
			} else {
				return false
			}
		}
		content := state[left:right]
		code := candidateAt(content, start-left, end-left)
		if code != "" && start == left && left > contentStart &&
			codeAtUnlabeledBodyStart(strings.TrimSuffix(state[contentStart:left], "\nBody: "), content) == code {
			return true
		}
		for _, label := range otpLabel.FindAllStringIndex(content, -1) {
			if code != "" && scoreCandidate(content, start-left, end-left, label, code) > 0 {
				return true
			}
		}
		return false
	}
	if match(span[0], span[1]) {
		return true
	}
	// REST 与自定义网关可能使用字符偏移；必须回查完全一致的原文片段。
	start, end := len(limitRunes(state, span[0])), len(limitRunes(state, span[1]))
	return start < end && match(start, end)
}

type TestResult struct {
	OK           bool    `json:"ok"`
	Code         string  `json:"code"`
	Confidence   float64 `json:"confidence"`
	Passes       int     `json:"passes"`
	LatencyMs    int64   `json:"latencyMs"`
	ErrorMessage string  `json:"errorMessage"`
}

func TestConnection(ctx context.Context, cfg config.OtpSettings, token string) (TestResult, error) {
	if cfg.ClairicURL() == "" || strings.TrimSpace(token) == "" {
		return TestResult{}, apperr.New(apperr.CodeOtpNotConfigured, "请填写服务地址或账号 ID，并提供 Workers AI 令牌")
	}
	const sample = "Unrelated invoice number: INV-998811. Login verification code: 482910. It expires in 5 minutes."
	start := time.Now()
	r, _, err := requestClairic(ctx, cfg.ClairicURL(), token, sample, 0)
	out := TestResult{OK: r.code == "482910" && err == nil, Passes: r.passes, LatencyMs: time.Since(start).Milliseconds()}
	if out.OK {
		out.Code, out.Confidence = r.code, r.confidence
	} else {
		out.ErrorMessage = "连接失败或模型未返回预期示例验证码"
	}
	return out, nil
}
