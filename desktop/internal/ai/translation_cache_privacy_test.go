package ai

import (
	"strings"
	"testing"

	"omnimail/internal/apperr"
)

func TestResumingSoftMailKeepsCrossBatchRedaction(t *testing.T) {
	f := newTranslationFixture(t, true)
	const text = "One\nTwo\nThree\nFour\nFive\nVerification code\nUse AB1234 here"
	if _, err := f.s.DB.Exec(`UPDATE messages SET body_text=? WHERE id='mail-a'`, text); err != nil {
		t.Fatal(err)
	}
	f.req.AllowSensitiveOverride = true
	g := NewGateway(nil)
	r, err := g.TranslateMail(t.Context(), f.s, f.req)
	if err != nil || r.CompletedSegments != 6 {
		t.Fatal("预期在第七条暂停", err)
	}
	check := func(batch []string) {
		t.Helper()
		if len(batch) != 1 || !strings.Contains(batch[0], "[REDACTED_CODE]") || strings.Contains(batch[0], "AB1234") {
			t.Fatal("跨批验证码必须脱敏")
		}
	}
	first, second := <-f.seen, <-f.seen
	if len(first) == 1 {
		first, second = second, first
	}
	if len(first) != 6 {
		t.Fatal("首批应发送六段")
	}
	check(second)
	f.reopen(t)
	if _, err := g.GetCachedMailTranslation(t.Context(), f.s, f.query); apperr.CodeOf(err) != apperr.CodeAiSensitiveSoftBlocked {
		t.Fatal("冷启动不应隐式复用上次放行")
	}
	r, err = g.TranslateMail(t.Context(), f.s, f.req)
	if err != nil || r.CompletedSegments != 7 {
		t.Fatal("重新放行后应只续翻剩余一条", err)
	}
	check(<-f.seen)
}
