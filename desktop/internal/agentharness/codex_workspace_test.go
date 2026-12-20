package agentharness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

func TestCodexThreadControl(t *testing.T) {
	var out bytes.Buffer
	rpc := newStdioRPC(&out, strings.NewReader(`{"id":1,"error":{"message":"unknown thread"}}`+"\n"))
	if _, err := codexEnsureThread(rpc, TurnRequest{RemoteSessionID: "old"}, ".", nil); err == nil || strings.Contains(out.String(), "thread/start") {
		t.Fatal("恢复失败时丢失会话")
	}
	rpc = newStdioRPC(io.Discard, strings.NewReader(`{"id":1,"result":{"thread":{"id":"fork"}}}`))
	if id, err := maintainCodexThread(rpc, "old", "fork", "."); err != nil || id != "fork" {
		t.Fatal(id, err)
	}
	rpc = newStdioRPC(io.Discard, strings.NewReader(`{"id":1,"result":{"thread":{"id":"old"}}}
{"id":2,"result":{}}
{"method":"turn/started","params":{"threadId":"old","turn":{"id":"t"}}}
{"method":"turn/completed","params":{"threadId":"another","turn":{"id":"t","status":"failed"}}}
{"method":"turn/completed","params":{"threadId":"old","turn":{"id":"t","status":"completed"}}}`))
	if _, err := maintainCodexThread(rpc, "old", "compact", "."); err != nil {
		t.Fatal(err)
	}
}

func TestCodexSummaryBoundariesMatchStreamAndHistory(t *testing.T) {
	sink := &collectSink{}
	acc := codexTurnAccumulator{sink: sink}
	send := func(method, params string) {
		t.Helper()
		if err := acc.handleMessage(rpcEnvelope{Method: method, Params: json.RawMessage(params)}); err != nil {
			t.Fatal(err)
		}
	}
	const delta = "item/reasoning/summaryTextDelta"
	send(delta, `{"itemId":"a","summaryIndex":0,"delta":"**检查"}`)
	send(delta, `{"itemId":"a","summaryIndex":0,"delta":"邮件**"}`)
	send("item/reasoning/summaryPartAdded", `{"itemId":"a","summaryIndex":1}`)
	send(delta, `{"itemId":"a","summaryIndex":1,"delta":"**核对日程**"}`)
	send("item/completed", `{"item":{"id":"a","type":"reasoning","summary":["**检查邮件**","**核对日程**"]}}`)
	send(delta, `{"itemId":"b","summaryIndex":0,"delta":"**准备回复**"}`)
	send("item/completed", `{"item":{"id":"c","type":"reasoning","summary":["最后检查"]}}`)
	send("item/completed", `{"item":{"id":"c","type":"reasoning","summary":["最后检查"]}}`)
	const expected = "**检查邮件**\n\n**核对日程**\n\n**准备回复**\n\n最后检查"
	if acc.reasonBuf.String() != expected || sink.reasoning.String() != expected {
		t.Fatalf("存储与实时摘要分段不一致 %q, %q", acc.reasonBuf.String(), sink.reasoning.String())
	}
}
func TestCodexSteerMustMatchTurn(t *testing.T) {
	in, out := io.Pipe()
	defer in.Close()
	defer out.Close()
	c := codexControl{threadID: "thread", turnID: "turn", rpc: newStdioRPC(out, strings.NewReader(""))}
	defer c.finish()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- c.steer(ctx, "补充要求") }()
	var msg rpcEnvelope
	if err := json.NewDecoder(in).Decode(&msg); err != nil || msg.Method != "turn/steer" || !bytes.Contains(msg.Params, []byte("expectedTurnId")) {
		t.Fatal(err)
	}
	c.resolve(rpcEnvelope{ID: msg.ID, Result: json.RawMessage(`{"turnId":"another"}`)})
	if err := <-result; err == nil {
		t.Fatal("错误的轮次被确认")
	}
}
func TestCodexEventsDoNotDuplicateMessages(t *testing.T) {
	acc := codexTurnAccumulator{activeID: "a", outcome: TurnOutcome{RemoteSessionID: "t"}}
	send := func(method, value string) {
		if err := acc.handleMessage(rpcEnvelope{Method: method, Params: json.RawMessage(value)}); err != nil {
			t.Fatal(err)
		}
	}
	send("item/agentMessage/delta", `{"turnId":"a","itemId":"m1","delta":"草"}`)
	send("item/completed", `{"turnId":"a","item":{"id":"m1","type":"agentMessage","text":"草稿"}}`)
	send("item/completed", `{"turnId":"a","item":{"id":"m1","type":"agentMessage","text":"草稿"}}`)
	send("item/agentMessage/delta", `{"threadId":"other","itemId":"m2","delta":"错误内容"}`)
	send("item/completed", `{"turnId":"a","item":{"id":"m2","type":"agentMessage","text":"完成"}}`)
	send("turn/completed", `{"turn":{"id":"old","status":"completed"}}`)
	send("turn/plan/updated", `{"turnId":"a","plan":[{"step":"整理","status":"completed"}]}`)
	send("thread/tokenUsage/updated", `{"turnId":"a","tokenUsage":{"last":{"totalTokens":99},"modelContextWindow":2000}}`)
	if acc.done || acc.contentBuf.String() != "草稿\n\n完成" || len(acc.progress.Plan) != 1 || acc.progress.Usage.Total != 99 || acc.progress.Window != 2000 {
		t.Fatal("流式结果与快照不一致")
	}
}
