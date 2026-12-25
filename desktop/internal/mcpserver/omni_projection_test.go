package mcpserver

import (
	"strings"
	"testing"

	"omnimail/internal/ai"
	"omnimail/internal/documentread"
)

func TestOmniFileProjectionBeforePaging(t *testing.T) {
	input := "中 private@example.test 文"
	g := &GuardContext{Ctx: t.Context(), projectMaterial: ai.RedactOutgoingPrompt}
	var got strings.Builder
	req := materialInput{Mode: "text", PageRequest: documentread.PageRequest{Limit: 5}}
	for i := 0; i < 10; i++ {
		result, err := readMaterial(g, "note.txt", "text/plain", strings.NewReader(input), int64(len(input)), req)
		if err != nil {
			t.Fatal(err)
		}
		got.WriteString(strField(result.Data, "text"))
		if result.Data["hasMore"] != true {
			break
		}
		req.Version = strField(result.Data, "contentSha256")
		req.Offset = result.Data["nextOffset"].(int)
	}
	if got.String() != "中 [REDACTED_EMAIL] 文" {
		t.Fatal(got.String())
	}
}
