package ai

import (
	"strings"
	"testing"
)

func TestOTPGuardRemainsIndependentOfExtraction(t *testing.T) {
	for _, body := range []string{"認証コード: aK7pxZ", "인증번호: 482910", "一次性口令：G-482910"} {
		if cls := ClassifySensitiveMail("inbox", "安全提醒", body+strings.Repeat(" 附注", 900), "", "", "", false); cls.Tier != SensitiveSoft {
			t.Fatal("验证码邮件不得绕过普通 AI 摘要的默认拦截")
		}
		if !strings.Contains(RedactOTPValues(body), "[REDACTED_CODE]") {
			t.Fatal("验证码脱敏覆盖缺失")
		}
	}
}
