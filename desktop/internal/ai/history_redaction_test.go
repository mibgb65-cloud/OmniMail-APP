package ai

import (
	"strings"
	"testing"
)

func TestRedactHistoryAddressTokens(t *testing.T) {
	got := redactHistoryPrompt("历史发给 [地址2] 和 user@example.test")
	if strings.Contains(got, "[地址") || strings.Count(got, "[REDACTED_EMAIL]") != 2 {
		t.Fatalf("历史地址代号未脱敏: %q", got)
	}
}
