package otp

import (
	"context"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"omnimail/internal/config"
)

func liveInput(subject, body string) ExtractInput {
	now := time.Now()
	return ExtractInput{
		Folder: "inbox", IsNew: true, IsIncremental: true, Subject: subject,
		BodyText: body, SenderEmail: "noreply@github.com", ReceivedAt: now.Add(-time.Minute), Now: now,
	}
}

func TestLocalGoldenCorpus(t *testing.T) {
	// 合成邮件按常见模板编写，不使用真实邮箱地址或登录凭据。
	corpus := []struct{ name, subject, body, code string }{
		{"GitHub", "Sign-in verification code", "Your verification code is 482910.", "482910"},
		{"Google", "Google verification code", "G-482910 is your Google verification code.", "G-482910"},
		{"Apple", "Apple ID", "Your Apple ID verification code: 482 910", "482910"},
		{"Steam", "Steam Guard", "Login code: K7P9M2", "K7P9M2"},
		{"Cloudflare", "One-time code", "Your one-time code is 6349. It expires in 5 minutes.", "6349"},
		{"WeChat", "微信安全中心", "微信验证码：810225，5分钟内有效。", "810225"},
		{"Alipay", "支付宝身份校验", "订单号 410961。安全校验码为 43212517。", "43212517"},
		{"bank", "个人网银", "您的动态口令为：773921。请勿告知任何人。", "773921"},
		{"JP", "ログイン", "認証コード：710824。有効期限は5分です。", "710824"},
		{"KR", "로그인", "인증번호: 530126. 10분 동안 유효합니다.", "530126"},
		{"subject", "Security code: 972821", "Do not share it.", "972821"},
		{"bare body", "Your verification code", "372681\nDo not share this code.", "372681"},
		{"letters and numbers", "Your login", "Sign-in code: k9P25x", "k9P25x"},
		{"leading zero", "Access code", "Access code: 00193.", "00193"},
		{"TW", "裝置登入", "您的驗證碼為 519829。", "519829"},
		{"order and price", "Sign in", "Order 930246; total $5099. OTP: 123879; valid for 4 minutes.", "123879"},
		{"year", "Sign in", "2025 release. Verification code is 73649122.", "73649122"},
		{"quoted reply", "Authentication", "Authentication code: 114970\n> old OTP 716284", "114970"},
		{"signature", "OTP", "Use this one-time passcode: 230015\n-- \nSecurity code: 229136", "230015"},
		{"invoice", "Invoice 998811", "Total $482910.00; order number 715815.", ""},
		{"tracking", "Shipping notice", "Tracking number 64027912", ""},
		{"newsletter", "Discount", "Promo code 482910 for $5000 off!", ""},
		{"reset", "Reset your password", "Click https://example.test/reset/482910 to reset your password.", ""},
		{"reset mentions code", "Reset", "Follow https://example.test/reset/482910 instead of a verification code.", ""},
		{"technical", "HTTP 404", "SHA-256 and UTF-16 do not support RFC 8620.", ""},
		{"technical with label", "OTP integration", "OTP HTTP 5180", ""},
		{"status", "Login code not sent", "Verification code status 4040.", ""},
		{"port", "Debug OTP", "Verification code port 8080", ""},
		{"numeric receipt", "Your account", "Verification code reference ID 983430", ""},
		{"four-digit year", "Security code", "Security code: 2026", ""},
		{"currency", "No OTP", "OTP: $8401.20", ""},
		{"decimal", "No OTP", "OTP: 3651.74", ""},
		{"phone", "Login", "Verification code support phone 8005559310", ""},
		{"postal", "Delivery", "Postal code: 49310", ""},
		{"bare receipt", "Verification code not included", "482910 is your invoice number.", ""},
		{"keyword as address", "Support", "Verification code: login482910@example.test", ""},
		{"too long", "OTP", "One-time code: 12345678912", ""},
		{"language word", "Verification code", "Your verification code: password.", ""},
		{"no digits", "確認コード", "確認コード: KYAA", ""},
		{"old quote", "Re: Security code", "> Security code 482910", ""},
		{"standard offer", "Limited offer", "订单号 480128，优惠价 ¥4859。", ""},
	}
	cfg := config.OtpSettings{OtpExtractEnabled: true, OtpEngine: config.OtpEngineLocal}
	for _, tc := range corpus {
		t.Run(tc.name, func(t *testing.T) {
			in := liveInput(tc.subject, tc.body)
			if ShouldAttemptExtraction(in) != (tc.code != "") {
				t.Error("预筛结果不符")
			}
			result, err := Extract(context.Background(), cfg, "", in)
			if err != nil || (tc.code == "" && result != nil) || (tc.code != "" && (result == nil || result.Code != tc.code)) {
				t.Fatal("黄金语料提取结果不符")
			}
		})
	}
}

func TestEligibilityAndCompactState(t *testing.T) {
	for _, change := range []func(*ExtractInput){
		func(i *ExtractInput) { i.Folder = "spam" },
		func(i *ExtractInput) { i.IsNew = false },
		func(i *ExtractInput) { i.IsIncremental = false },
		func(i *ExtractInput) { i.ReceivedAt = i.Now.Add(-11 * time.Minute) },
		func(i *ExtractInput) { i.ReceivedAt = i.Now.Add(time.Hour) },
		func(i *ExtractInput) {
			i.Headers = "Received: from some-host\r\nList-Unsubscribe: <https://example.test>"
		},
		func(i *ExtractInput) { i.Headers = "Precedence: bulk\r\n" },
		func(i *ExtractInput) { i.Headers = "list-id: newsletter" },
	} {
		in := liveInput("OTP", "Your OTP: 482910.")
		change(&in)
		if ShouldAttemptExtraction(in) {
			t.Fatal("非增量、过期或群发邮件不得进入提取")
		}
	}
	state := BuildCompactState("测试", "示例", "private@example.test", "",
		"<p>验证码：482910</p><a href='https://example.test/private'>登录</a><script>SECRET</script>"+strings.Repeat("文", 3000))
	if utf8.RuneCountInString(state) != 2000 || !strings.Contains(state, "验证码：482910") ||
		strings.Contains(state, "private") || strings.Contains(state, "SECRET") || strings.Contains(state, "<") {
		t.Fatal("请求状态没有正确限长或净化")
	}
}

func BenchmarkPrefilter(b *testing.B) {
	in := liveInput("Newsletter: order and shipping info", strings.Repeat("An order number 614876 with shipping details. ", 45))
	for b.Loop() {
		ShouldAttemptExtraction(in)
	}
}

func BenchmarkLocalExtract(b *testing.B) {
	in := liveInput("Security code", "OTP: 629135. It is valid for 5 minutes.")
	cfg := config.OtpSettings{OtpExtractEnabled: true, OtpEngine: config.OtpEngineLocal}
	for b.Loop() {
		_, _ = Extract(context.Background(), cfg, "", in)
	}
}
