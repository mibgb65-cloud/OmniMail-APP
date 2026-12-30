package agentharness

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"runtime"
)

func runMockAgyProcess() {
	for _, a := range os.Args {
		switch a {
		case "--version":
			_, _ = io.WriteString(os.Stdout, "agy 2.0.4\n")
			return
		case "models":
			_, _ = io.WriteString(os.Stdout, "gemini-4-neon-xhigh\tGemini 4 Neon (XHigh)\nclaude-opus-4-6-thinking\tClaude Opus 4.6 (Thinking)\n")
			return
		}
	}
	sc, enc := bufio.NewScanner(os.Stdin), json.NewEncoder(os.Stdout)
	var activeModel string
	var promptID json.RawMessage
	for sc.Scan() {
		var req rpcEnvelope
		if json.Unmarshal(sc.Bytes(), &req) != nil {
			continue
		}
		if req.Method == "" && len(req.ID) > 0 {
			var permOut struct{ Outcome struct{ OptionID string } }
			_ = json.Unmarshal(req.Result, &permOut)
			msg := "权限结果:" + permOut.Outcome.OptionID
			if activeModel != "" {
				msg += "[" + activeModel + "]"
			}
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0", "method": "session/update",
				"params": map[string]any{"update": map[string]any{"sessionUpdate": "agent_message_chunk", "delta": msg}},
			})
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": promptID, "result": map[string]string{"stopReason": "end_turn"}})
			return
		}
		switch req.Method {
		case "initialize":
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"protocolVersion": 1, "authenticated": true}})
		case "session/new":
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]string{"sessionId": "acp-sess-9"}})
		case "session/set_model":
			var mp struct {
				ModelID string `json:"modelId"`
			}
			_ = json.Unmarshal(req.Params, &mp)
			activeModel = mp.ModelID
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
		case "session/prompt":
			promptID = req.ID
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0", "method": "session/update",
				"params": map[string]any{"update": map[string]any{"sessionUpdate": "agent_thought_chunk", "delta": "先检查只读资料库"}},
			})
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0", "id": 77, "method": "session/request_permission",
				"params": map[string]any{
					"toolName": "bash_exec",
					"options":  []map[string]string{{"optionId": "allow_once", "kind": "allow"}, {"optionId": "reject_bash", "kind": "reject"}},
				},
			})
		}
	}
}

func runMockClaudeProcess() {
	var cfgPath, chosenModel string
	for i, a := range os.Args {
		switch a {
		case "--version":
			_, _ = io.WriteString(os.Stdout, "1.0.32 (Claude Code)\n")
			return
		case "status":
			_, _ = io.WriteString(os.Stdout, `{"loggedIn":true}`)
			return
		case "--acp":
			runMockCodeBuddyACP()
			return
		case "--mcp-config":
			if i+1 < len(os.Args) {
				cfgPath = os.Args[i+1]
			}
		case "--model":
			if i+1 < len(os.Args) {
				chosenModel = os.Args[i+1]
			}
		}
	}
	if os.Getenv("MOCK_STREAM_PERM_REQ") == "1" {
		runMockStreamPermProcess(cfgPath)
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() {
		return
	}
	if os.Getenv("MOCK_CBC_UNAUTH") == "1" {
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(map[string]any{"type": "assistant", "session_id": "cbc-unauth", "message": map[string]any{"content": []map[string]string{{"type": "text", "text": "Authentication required. Please use /login command to sign in to your account"}}}})
		_ = enc.Encode(map[string]any{"type": "result", "session_id": "cbc-unauth", "is_error": true, "result": "Authentication required. Please use /login command to sign in to your account"})
		return
	}
	if st, err := os.Stat(cfgPath); err != nil || st.Size() == 0 {
		os.Exit(2)
	} else if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		os.Exit(3)
	}
	reply := "周二 15:00 空闲可用。"
	if chosenModel != "" {
		reply += "[" + chosenModel + "]"
	}
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "stream_event", "session_id": "claude-sess-42", "event": map[string]any{"delta": map[string]string{"type": "thinking_delta", "thinking": "分析日历冲突"}}})
	_ = enc.Encode(map[string]any{"type": "assistant", "session_id": "claude-sess-42", "message": map[string]any{"content": []map[string]string{{"type": "tool_use", "name": "mcp__omnimail__list_calendar_events"}}}})
	_ = enc.Encode(map[string]any{"type": "stream_event", "session_id": "claude-sess-42", "event": map[string]any{"delta": map[string]string{"type": "text_delta", "text": reply}}})
	_ = enc.Encode(map[string]any{"type": "result", "session_id": "claude-sess-42", "result": reply})
}
