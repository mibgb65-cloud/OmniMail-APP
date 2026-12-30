package agentharness

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func runMockCodexProcess() {
	for _, a := range os.Args {
		if a == "--version" {
			_, _ = io.WriteString(os.Stdout, "codex-cli 0.173.0\n")
			return
		}
		if a == "--with-api-key" {
			apiKey, err := io.ReadAll(os.Stdin)
			if err != nil || strings.TrimSpace(string(apiKey)) != "api-key-fixture" {
				os.Exit(9)
			}
			_ = os.WriteFile(filepath.Join(os.Getenv("CODEX_HOME"), "auth.json"), []byte("fixture"), 0o600)
			return
		}
	}
	sc := bufio.NewScanner(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	slow := os.Getenv("MOCK_CODEX_SLOW") == "1"
	for sc.Scan() {
		var req rpcEnvelope
		if json.Unmarshal(sc.Bytes(), &req) != nil || req.Method == "" {
			continue
		}
		switch req.Method {
		case "initialize":
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"userAgent": "codex"}})
		case "mcpServerStatus/list":
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"data": []any{}}})
		case "account/read":
			if os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_api_only" {
				_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{
					"account": nil, "requiresOpenaiAuth": false,
				}})
				continue
			}
			if os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_magpie" {
				_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{
					"account": nil, "requiresOpenaiAuth": true,
				}})
				continue
			}
			if os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_signed_out" || os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_unselected_magpie" {
				_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{
					"account": nil, "requiresOpenaiAuth": true,
				}})
				continue
			}
			accountType := "chatgpt"
			if strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "" {
				accountType = "apiKey"
			} else if _, err := os.Stat(filepath.Join(os.Getenv("CODEX_HOME"), "auth.json")); err == nil {
				accountType = "apiKey"
			}
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"account": map[string]string{"type": accountType}}})
		case "config/read":
			config := map[string]any{"model_provider": "", "model_providers": map[string]any{}}
			if os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_magpie" {
				config["model_provider"] = "magpie"
			}
			if os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_magpie" || os.Getenv("GO_AGENTHARNESS_MOCK_MODE") == "codex_unselected_magpie" {
				config["model_providers"] = map[string]any{"magpie": map[string]any{
					"wire_api": "responses", "experimental_bearer_token": "fixture-bearer-token",
				}}
			}
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"config": config}})
		case "model/list":
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"data": []map[string]any{
				{"id": "gpt-5.4", "displayName": "GPT-5.4", "isDefault": true},
				{"id": "o3-pro", "displayName": "o3 Pro", "isDefault": false},
				{"id": "internal-hidden", "displayName": "Hidden", "hidden": true},
			}}})
		case "thread/start":
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"thread": map[string]string{"id": "thr-codex-1"}}})
		case "turn/start":
			var p struct {
				Model string `json:"model"`
			}
			_ = json.Unmarshal(req.Params, &p)
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{"turn": map[string]string{"id": "turn-1", "status": "inProgress"}}})
			_ = enc.Encode(map[string]any{"method": "item/reasoning/summaryTextDelta", "params": map[string]string{"delta": "核对阶梯报价与周二日程"}})
			_ = enc.Encode(map[string]any{"method": "item/mcpToolCall/completed", "params": map[string]any{"toolName": "search_messages", "summary": "命中 3 封", "status": "allowed", "durationMs": 28}})
			if slow {
				continue
			}
			suffix := "请确认发送。"
			if p.Model != "" {
				suffix += "[" + p.Model + "]"
			}
			_ = enc.Encode(map[string]any{"method": "item/agentMessage/delta", "params": map[string]string{"delta": "已为你生成报价草稿，"}})
			_ = enc.Encode(map[string]any{"method": "item/agentMessage/delta", "params": map[string]string{"delta": suffix}})
			_ = enc.Encode(map[string]any{"method": "turn/completed", "params": map[string]any{"turn": map[string]string{"id": "turn-1", "status": "completed"}}})
			return
		case "turn/interrupt":
			_ = enc.Encode(map[string]any{"id": req.ID, "result": map[string]any{}})
			_ = enc.Encode(map[string]any{"method": "turn/completed", "params": map[string]any{"turn": map[string]string{"id": "turn-1", "status": "interrupted"}}})
			return
		}
	}
}
