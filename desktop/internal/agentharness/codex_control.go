package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// 运行中的请求由唯一的读循环分发响应。补充指令必须得到 app-server 确认。
type codexControl struct {
	rpc              *stdioRPC
	threadID, turnID string
	mu               sync.Mutex
	next             int
	pending          map[string]chan error
	catalogs         map[string]chan rpcEnvelope
	closed           bool
}

func (c *codexControl) steer(ctx context.Context, text string) error {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 16000 || !utf8.ValidString(text) {
		return errors.New("请输入 1 至 16000 个字符的补充指令")
	}
	c.mu.Lock()
	if c.closed || c.turnID == "" || ctx.Err() != nil {
		c.mu.Unlock()
		return ErrInterrupted
	}
	c.next++
	id := "omni-steer-" + strconv.Itoa(c.next)
	ack := make(chan error, 1)
	if c.pending == nil {
		c.pending = make(map[string]chan error)
	}
	c.pending[id] = ack
	c.mu.Unlock()
	defer func() { c.mu.Lock(); delete(c.pending, id); c.mu.Unlock() }()
	err := c.rpc.sendRaw(map[string]any{"id": id, "method": "turn/steer", "params": map[string]any{
		"threadId": c.threadID, "expectedTurnId": c.turnID,
		"input": []map[string]string{{"type": "text", "text": text}},
	}})
	if err != nil {
		return ErrProtocolFailed
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ack:
		return err
	}
}

func (c *codexControl) resolve(message rpcEnvelope) {
	var id string
	if json.Unmarshal(message.ID, &id) != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if result := c.catalogs[id]; result != nil {
		delete(c.catalogs, id)
		result <- message
		return
	}
	ack := c.pending[id]
	if ack == nil {
		return
	}
	delete(c.pending, id)
	var result struct{ TurnID string }
	if len(message.Error) > 0 && string(message.Error) != "null" || json.Unmarshal(message.Result, &result) != nil || result.TurnID != c.turnID {
		ack <- errors.New("Codex 未接受补充指令，请检查当前回复状态后重试")
		return
	}
	ack <- nil
}

func (c *codexControl) finish() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	for id, result := range c.catalogs {
		delete(c.catalogs, id)
		close(result)
	}
	for k, ack := range c.pending {
		ack <- ErrInterrupted
		delete(c.pending, k)
	}
}

// 只使用当前 Codex 回合回传的文本，完成快照覆盖同一 item 的流式片段。
func (a *codexTurnAccumulator) updateText(id, text string, final bool) {
	if text == "" {
		return
	}
	if a.messages == nil {
		a.messages = make(map[string]string)
	}
	prev, exists := a.messages[id]
	if !exists {
		a.messageIDs = append(a.messageIDs, id)
	}
	if final {
		a.messages[id] = text
	} else {
		a.messages[id] = prev + text
	}
	if final && exists && prev == text {
		return
	}
	before := a.contentBuf.String()
	if final || id != a.messageIDs[len(a.messageIDs)-1] {
		a.contentBuf.Reset()
		for i, itemID := range a.messageIDs {
			if i > 0 {
				a.contentBuf.WriteString("\n\n")
			}
			a.contentBuf.WriteString(a.messages[itemID])
		}
	} else {
		if !exists && len(a.messageIDs) > 1 {
			a.contentBuf.WriteString("\n\n")
		}
		a.contentBuf.WriteString(text)
	}
	after := a.contentBuf.String()
	if a.sink == nil || before == after {
		return
	}
	if strings.HasPrefix(after, before) {
		a.sink.OnTextDelta(after[len(before):])
		return
	}
	if target, ok := a.sink.(interface{ OnTextSnapshot(string) }); ok {
		target.OnTextSnapshot(after)
	}
}
