package agentharness

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"sync"
)

type streamJsonTurnEnv struct {
	profileDir          string
	workDir             string
	advancedPermissions bool
	stdin               io.WriteCloser
	stdinMu             sync.Mutex
	closeOnce           sync.Once
}

func (e *streamJsonTurnEnv) writeLine(payload any) error {
	e.stdinMu.Lock()
	defer e.stdinMu.Unlock()
	return json.NewEncoder(e.stdin).Encode(payload)
}

func (e *streamJsonTurnEnv) closeStdin() {
	e.closeOnce.Do(func() {
		e.stdinMu.Lock()
		_ = e.stdin.Close()
		e.stdinMu.Unlock()
	})
}

func consumeStreamJsonTurn(
	ctx context.Context,
	in io.WriteCloser,
	out io.Reader,
	prompt string,
	images []ImageAttachment,
	profileDir, workDir string,
	advancedPermissions bool,
	outcome *TurnOutcome,
	sink EventSink,
) (content string, reasoning string, isErrResult bool, sendErr error) {
	env := &streamJsonTurnEnv{
		profileDir: profileDir, workDir: workDir,
		advancedPermissions: advancedPermissions, stdin: in,
	}
	defer env.closeStdin()

	userContent, buildErr := buildStreamJsonUserContent(prompt, images)
	if buildErr != nil {
		return "", "", false, buildErr
	}
	userMsg := map[string]any{
		"type": "user",
		"message": map[string]any{
			"role":    "user",
			"content": userContent,
		},
	}
	if err := env.writeLine(userMsg); err != nil {
		return "", "", false, ErrProtocolFailed
	}

	var contentBuf, reasonBuf strings.Builder
	streamedText := false
	scanner := bufio.NewScanner(io.LimitReader(out, 32<<20))
	scanner.Buffer(make([]byte, 8192), 2<<20)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var header struct {
			Type    string `json:"type"`
			IsError bool   `json:"is_error"`
		}
		if json.Unmarshal(line, &header) == nil {
			if header.Type == "control_request" {
				handleStreamControlRequest(ctx, env, line, outcome, sink)
				continue
			}
			if header.Type == "result" {
				if header.IsError {
					isErrResult = true
				}
				parseClaudeStreamLine(line, &contentBuf, &reasonBuf, &streamedText, outcome, sink)
				env.closeStdin()
				continue
			}
		}
		parseClaudeStreamLine(line, &contentBuf, &reasonBuf, &streamedText, outcome, sink)
	}
	return strings.TrimSpace(contentBuf.String()), strings.TrimSpace(reasonBuf.String()), isErrResult, nil
}

func buildStreamJsonUserContent(prompt string, images []ImageAttachment) ([]map[string]any, error) {
	content := []map[string]any{{"type": "text", "text": prompt}}
	for _, image := range images {
		switch image.MimeType {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
		default:
			return nil, ErrProtocolFailed
		}
		if len(image.Data) == 0 || len(image.Data) > 8<<20 {
			return nil, ErrProtocolFailed
		}
		content = append(content, map[string]any{
			"type": "image",
			"source": map[string]string{
				"type": "base64", "media_type": image.MimeType,
				"data": base64.StdEncoding.EncodeToString(image.Data),
			},
		})
	}
	return content, nil
}

func handleStreamControlRequest(ctx context.Context, env *streamJsonTurnEnv, line []byte, outcome *TurnOutcome, sink EventSink) {
	var msg struct {
		RequestID string `json:"request_id"`
		Request   struct {
			Subtype  string          `json:"subtype"`
			ToolName string          `json:"tool_name"`
			Input    json.RawMessage `json:"input"`
		} `json:"request"`
	}
	if json.Unmarshal(line, &msg) != nil || msg.RequestID == "" {
		return
	}
	if msg.Request.Subtype != "can_use_tool" {
		_ = env.writeLine(map[string]any{
			"type": "control_response",
			"response": map[string]any{
				"subtype":    "error",
				"request_id": msg.RequestID,
				"error":      "unsupported control request subtype in OmniMail",
			},
		})
		return
	}

	policy := PermissionPolicy{
		ProfileDir: env.profileDir, WorkDir: env.workDir,
		AdvancedPermissions: env.advancedPermissions,
	}
	allowed, effTool, denyMsg := ResolveSinkPermissionWithPolicy(ctx, sink, msg.Request.ToolName, msg.Request.Input, policy)
	if allowed {
		var parsedInput any = map[string]any{}
		if len(msg.Request.Input) > 0 {
			_ = json.Unmarshal(msg.Request.Input, &parsedInput)
		}
		_ = env.writeLine(map[string]any{
			"type": "control_response",
			"response": map[string]any{
				"subtype":    "success",
				"request_id": msg.RequestID,
				"response": map[string]any{
					"allowed":      true,
					"behavior":     "allow",
					"updatedInput": parsedInput,
				},
			},
		})
		return
	}

	tr := ToolTraceItem{ToolName: effTool, Summary: denyMsg, Status: "denied"}
	outcome.ToolTraces = append(outcome.ToolTraces, tr)
	if sink != nil {
		sink.OnToolTrace(tr)
	}
	_ = env.writeLine(map[string]any{
		"type": "control_response",
		"response": map[string]any{
			"subtype":    "success",
			"request_id": msg.RequestID,
			"response": map[string]any{
				"allowed":  false,
				"behavior": "deny",
				"reason":   denyMsg,
				"message":  denyMsg,
			},
		},
	})
}
