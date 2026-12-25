package agentharness

import (
	"context"
	"encoding/json"
	"errors"
)

// 维护进程不携带邮件工具凭据。
func (d *CodexDriver) MaintainThread(ctx context.Context, req TurnRequest, action string) (string, error) {
	if req.RemoteSessionID == "" || (action != "fork" && action != "compact" && action != "archive" && action != "restore") {
		return "", ErrProtocolFailed
	}
	var id string
	err := d.withWorkspace(ctx, req.CredentialMode, req.ProfileDir, req.KnowledgeDir, func(rpc *stdioRPC, cwd string) error {
		var err error
		id, err = maintainCodexThread(rpc, req.RemoteSessionID, action, cwd)
		return err
	})
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return id, err
}

func maintainCodexThread(rpc *stdioRPC, threadID, action, cwd string) (string, error) {
	ref := map[string]string{"threadId": threadID}
	params := map[string]any{"excludeTurns": true, "threadId": threadID, "cwd": cwd, "sandbox": "read-only", "approvalPolicy": "never"}
	var response struct{ Thread struct{ ID string } }
	if action == "archive" {
		return threadID, rpc.call("thread/archive", ref, false, nil, nil)
	}
	if action == "restore" {
		if err := rpc.call("thread/unarchive", ref, false, &response, nil); err != nil {
			return "", err
		}
		if response.Thread.ID != threadID {
			return "", ErrProtocolFailed
		}
		return threadID, nil
	}
	if action == "fork" {
		if err := rpc.call("thread/fork", params, false, &response, nil); err != nil {
			return "", err
		}
		if response.Thread.ID == "" || response.Thread.ID == threadID {
			return "", ErrProtocolFailed
		}
		return response.Thread.ID, nil
	}
	if err := rpc.call("thread/resume", params, false, &response, nil); err != nil {
		return "", err
	}
	if response.Thread.ID != threadID {
		return "", ErrProtocolFailed
	}
	var complete bool
	var turnID string
	handle := func(msg rpcEnvelope) error {
		if msg.Method != "" && len(msg.ID) > 0 {
			return rpc.respondError(msg.ID, -32601, "unsupported request during compaction")
		}
		var p struct {
			ThreadID  string
			Turn      struct{ ID, Status string }
			WillRetry bool
		}
		if json.Unmarshal(msg.Params, &p) != nil || p.ThreadID != threadID {
			return nil
		}
		switch msg.Method {
		case "turn/started":
			turnID = p.Turn.ID
		case "turn/completed":
			if turnID != "" && turnID != p.Turn.ID {
				return nil
			}
			if p.Turn.Status != "completed" {
				return errors.New("Codex 对话压缩未完成，请稍后重试")
			}
			complete = true
		case "error":
			if !p.WillRetry {
				return ErrProtocolFailed
			}
		case "thread/compacted":
			complete = true
		}
		return nil
	}
	if err := rpc.call("thread/compact/start", ref, false, nil, handle); err != nil {
		return "", err
	}
	for !complete {
		msg, err := rpc.readMessage()
		if err != nil {
			return "", err
		}
		if err = handle(msg); err != nil {
			return "", err
		}
	}
	return threadID, nil
}
