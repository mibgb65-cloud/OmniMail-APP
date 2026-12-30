package omniagent

import (
	"strings"
	"testing"
)

func TestSanitizeHistoryAddresses(t *testing.T) {
	got := sanitizeHistoryAddresses("历史上发到 [地址1]，补充 [地址12] 与 [REDACTED_EMAIL]")
	if strings.Contains(got, "[地址") || strings.Count(got, "[REDACTED_EMAIL]") != 3 {
		t.Fatalf("历史地址代号未完全脱敏: %q", got)
	}
}
