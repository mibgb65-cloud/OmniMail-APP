package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
)

type rpcReadResult struct {
	msg rpcEnvelope
	err error
}

// waitCodeBuddyAuthFlow 采用非阻塞帧通道驱动 authenticate：
// 1. 若 CLI 在 codeBuddyAuthURLTimeout（12s）内既未返回已登录响应也未下发 _codebuddy.ai/authUrl（例如内部吞掉网络/代理错误），立即超时回收子进程；
// 2. 收到 _codebuddy.ai/authUrl 后拉起系统浏览器并等待用户完成扫码或主动取消。
func waitCodeBuddyAuthFlow(
	ctx context.Context, rpc *stdioRPC, methodID, authMode string,
	stderrBuf *limitedDiagBuf, reap func(), openURL func(string) error,
) error {
	const authReqID = 2
	if err := rpc.sendRaw(map[string]any{
		"jsonrpc": "2.0",
		"id":      authReqID,
		"method":  "authenticate",
		"params":  map[string]string{"methodId": methodID},
	}); err != nil {
		reap()
		return ErrProtocolFailed
	}

	msgCh := make(chan rpcReadResult, 8)
	go func() {
		for {
			m, err := rpc.readMessage()
			msgCh <- rpcReadResult{msg: m, err: err}
			if err != nil {
				return
			}
		}
	}()

	urlTimer := time.NewTimer(codeBuddyAuthURLTimeout)
	defer urlTimer.Stop()
	gotURL := false
	var openedOnce sync.Once

	for {
		var urlDeadline <-chan time.Time
		if !gotURL {
			urlDeadline = urlTimer.C
		}
		select {
		case <-ctx.Done():
			reap()
			return ctx.Err()
		case <-urlDeadline:
			reap()
			return errAuthURLTimeout
		case item := <-msgCh:
			if item.err != nil {
				reap()
				return wrapSubprocessError(item.err, stderrBuf, "")
			}
			msg := item.msg
			if msg.Method == "_codebuddy.ai/authUrl" {
				var p struct {
					AuthURL string `json:"authUrl"`
				}
				if json.Unmarshal(msg.Params, &p) == nil && isTrustedCodeBuddyAuthURL(p.AuthURL, authMode) {
					gotURL = true
					urlTimer.Stop()
					if openURL != nil {
						openedOnce.Do(func() { _ = openURL(strings.TrimSpace(p.AuthURL)) })
					}
				}
				continue
			}
			var gotID int
			if len(msg.ID) == 0 || msg.Method != "" || json.Unmarshal(msg.ID, &gotID) != nil || gotID != authReqID {
				continue
			}
			if len(msg.Error) > 0 && string(msg.Error) != "null" {
				var rpcErr struct {
					Message string `json:"message"`
				}
				if json.Unmarshal(msg.Error, &rpcErr) == nil && strings.TrimSpace(rpcErr.Message) != "" {
					reap()
					return errors.New(strings.TrimSpace(rpcErr.Message))
				}
				reap()
				return ErrProtocolFailed
			}
			return nil
		}
	}
}
