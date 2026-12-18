package agentharness

import (
	"bytes"
	"strings"
	"testing"
)

func TestCodexHistoryPaginationAndVisibleText(t *testing.T) {
	var sent bytes.Buffer
	rpc := newStdioRPC(&sent, strings.NewReader(`{"id":1,"result":{"thread":{"id":"omni","historyMode":"paginated"}}}
{"id":2,"result":{"nextCursor":"next","data":[{"id":"recent","items":[{"type":"agentMessage","id":"2","text":"回复"}]},{"id":"old","items":[{"type":"userMessage","id":"1","content":[{"type":"text","text":"提问"},{"type":"skill","path":"unused"}]},{"type":"mcpToolCall","text":"工具原始数据"}]}]}}`))
	page, err := readCodexHistory(rpc, "omni", "before")
	if err != nil || page.NextCursor != "next" || len(page.Entries) != 2 || page.Entries[0].Text != "提问" || page.Entries[1].Text != "回复" || !strings.Contains(sent.String(), `"cursor":"before"`) {
		t.Fatalf("分页读取失败 %v", err)
	}
	rpc = newStdioRPC(&sent, strings.NewReader(`{"id":1,"result":{"thread":{"id":"other"}}}`))
	if _, err := readCodexHistory(rpc, "omni", ""); err == nil {
		t.Fatal("返回了错误的会话")
	}
}

func TestCodexQuotaUsesCodexWindows(t *testing.T) {
	var sent bytes.Buffer
	rpc := newStdioRPC(&sent, strings.NewReader(`{"id":1,"result":{"rateLimits":{"primary":{"usedPercent":81}},"rateLimitsByLimitId":{"codex":{"primary":{"usedPercent":20,"windowDurationMins":300,"resetsAt":1770000000},"secondary":{"usedPercent":119}}}}}`))
	windows, err := readCodexQuota(rpc)
	if err != nil || len(windows) != 1 || windows[0].UsedPercent != 20 || windows[0].WindowDurationMins != 300 {
		t.Fatal("额度窗口匹配错误")
	}
}
