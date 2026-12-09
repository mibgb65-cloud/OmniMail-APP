package agentharness

import "testing"

func TestNormalizeAgyToolName(t *testing.T) {
	cases := []struct {
		toolName string
		title    string
		want     string
	}{
		{"", "Run mcp_omnimail_get_workspace_context", "mcp__omnimail__get_workspace_context"},
		{"mcp_omnimail_get_thread", "Run mcp_omnimail_get_thread", "mcp__omnimail__get_thread"},
		{"mcp__omnimail__search_messages", "", "mcp__omnimail__search_messages"},
		{"Read", "Read README.md", "Read"},
	}
	for _, tc := range cases {
		if got := normalizeAgyToolName(tc.toolName, tc.title); got != tc.want {
			t.Fatalf("normalizeAgyToolName(%q, %q) = %q, want %q", tc.toolName, tc.title, got, tc.want)
		}
	}
}
