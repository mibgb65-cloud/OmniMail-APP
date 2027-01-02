package omniagent

import (
	"context"
	"strings"
	"sync"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

// 每个请求都有自己的临时序号。流式文本只发到界面，完整答复经复核后由 save 写入。
func (rt Runtime) askForReply(ctx context.Context, r *Run, cfg ai.ProviderConfig, input ai.AgentRequest) (ai.AgentResponse, error) {
	if r.Background || r.NoStream || rt.Notify == nil {
		result, err := rt.ask(ctx, cfg, input, r.Progress.Mode)
		if err != nil && rt.finishSentOnTimeout(ctx, r, err) {
			return ai.AgentResponse{Text: r.writeSummary()}, nil
		}
		return result, err
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	mailRefs := r.streamMailRefs()
	// 首轮尚未读取所选资料时，纯文本结果会被下一轮带资料的请求替代。
	awaitingSource := len(r.Rounds) == 0 && r.Progress.Mode == "unknown" && r.hasTextSources()
	receiptOnly := r.ReviewAnswer || r.requiresWriteReceipt()
	var mu sync.Mutex
	var timer *time.Timer
	var pending string
	var last time.Time
	var seq int
	publish := func(text string) {
		if ctx.Err() != nil || rt.Session.Ctx.Err() != nil || !config.ValidAiText(text, 32000) {
			return
		}
		if r.claimsWrite(text) || !r.validReferences(text) || !r.validTimes(text, "", true) {
			return
		}
		if !rt.canStream(ctx, r, mailRefs) {
			cancel(ErrScope)
			return
		}
		last = time.Now()
		seq++
		snapshot := *r
		snapshot.Progress.StreamSeq = seq
		rt.Notify(&snapshot, text)
	}
	flush := func() {
		mu.Lock()
		defer mu.Unlock()
		if pending != "" {
			publish(pending)
		}
		pending = ""
		timer = nil
	}
	input.OnText = func(text string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := rt.Session.Ctx.Err(); err != nil {
			return err
		}
		if awaitingSource || receiptOnly || strings.TrimSpace(text) == "" {
			return nil
		}
		mu.Lock()
		defer mu.Unlock()
		// 首段直接显示。后续同一帧只保留最新内容，网络停顿时也能按时送达。
		if timer != nil {
			pending = text
		} else if remaining := 40*time.Millisecond - time.Since(last); remaining > 0 {
			pending = text
			timer = time.AfterFunc(remaining, flush)
		} else {
			publish(text)
		}
		return ctx.Err()
	}
	result, err := rt.ask(ctx, cfg, input, r.Progress.Mode)
	mu.Lock()
	defer mu.Unlock()
	if timer != nil {
		timer.Stop()
		if err == nil && len(result.Calls) == 0 && pending != "" {
			publish(pending)
		}
		pending = ""
	}
	if seq > 0 && (err != nil || len(result.Calls) > 0) && ctx.Err() == nil && rt.Session.Ctx.Err() == nil {
		// 某些协议先推正文再声明工具。撤回本轮临时文字，避免把计划显示成执行结果。
		snapshot := *r
		snapshot.Progress.StreamSeq = seq + 1
		rt.Notify(&snapshot, "")
	}
	if context.Cause(ctx) == ErrScope {
		return ai.AgentResponse{}, ErrScope
	}
	return result, err
}
