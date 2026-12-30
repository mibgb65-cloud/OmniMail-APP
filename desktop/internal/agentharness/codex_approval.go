package agentharness

import (
	"context"
	"encoding/json"
	"strings"
)

func parseCodexMcpToolEvent(method string, raw json.RawMessage) (ToolTraceItem, bool) {
	var ev struct {
		CallID, ItemID                  string
		ToolName, Name, Summary, Status string
		DurationMs                      int64 `json:"durationMs"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return ToolTraceItem{}, false
	}
	name := firstNonEmpty(ev.ToolName, ev.Name)
	if name == "" {
		return ToolTraceItem{}, false
	}
	st := ev.Status
	if st == "" {
		st = "allowed"
		if strings.HasSuffix(method, "/started") {
			st = "running"
		}
	}
	return ToolTraceItem{CallID: firstNonEmpty(ev.CallID, ev.ItemID), ToolName: name, Summary: strings.TrimSpace(ev.Summary), Status: st, DurationMs: ev.DurationMs}, true
}

func (a *codexTurnAccumulator) handleCodexApprovalRequest(msg rpcEnvelope) {
	lower := strings.ToLower(msg.Method)
	if !strings.Contains(lower, "approval") && !strings.Contains(lower, "permission") {
		_ = a.rpc.respondError(msg.ID, -32601, "unsupported method in OmniMail")
		return
	}
	if strings.Contains(lower, "permissions") {
		_ = a.rpc.respondError(msg.ID, -32601, "permission escalation denied in OmniMail")
		return
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	tool := msg.Method
	if strings.Contains(lower, "filechange") || strings.Contains(lower, "applypatch") {
		tool = "Write"
	}
	policy := PermissionPolicy{
		ProfileDir: a.profileDir, WorkDir: a.workDir,
		AdvancedPermissions: a.advancedPermissions,
	}
	allowed, effTool, denyMsg := ResolveSinkPermissionWithPolicy(ctx, a.sink, tool, msg.Params, policy)
	if allowed {
		_ = a.rpc.respondResult(msg.ID, map[string]string{"decision": "accept"})
		return
	}
	tr := ToolTraceItem{ToolName: effTool, Summary: denyMsg, Status: "denied"}
	a.outcome.ToolTraces = append(a.outcome.ToolTraces, tr)
	if a.sink != nil {
		a.sink.OnToolTrace(tr)
	}
	_ = a.rpc.respondResult(msg.ID, map[string]string{"decision": "decline"})
}
