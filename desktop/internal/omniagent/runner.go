package omniagent

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"omnimail/internal/ai"
)

// 每次执行绑定一个工作空间和一条运行记录。Eino 调度各轮，应用只持久化核验后的投影。
type execution struct {
	Runtime
	run     *Run
	started time.Time
	pending []ai.AgentCall
}

func (rt Runtime) Execute(parent context.Context, r *Run) error {
	if r.Status != "running" {
		return ErrStale
	}
	ctx, cancel := context.WithTimeout(parent, MaxActive-r.Elapsed)
	defer cancel()
	e := &execution{Runtime: rt, run: r, started: time.Now().Add(-r.Elapsed)}
	answer, err := e.runAgent(ctx)
	r.Elapsed = time.Since(e.started)
	if errors.Is(err, ErrStale) {
		return err
	}
	if err == nil && ctx.Err() == nil && rt.Session.Ctx.Err() == nil {
		if w := r.Progress.Waiting; w != nil {
			status := "waiting_permission"
			if w.Kind == "request_input" {
				status = "waiting_input"
			}
			return rt.save(r, status, "")
		}
		if _, _, err = rt.settings(ctx, r); err == nil {
			if len(r.Rounds) > 0 && r.Progress.Mode == "unknown" && r.hasAllowedTrace() {
				r.Progress.Mode = "tools"
				_ = setMode(rt.Session.DB, r.Target, "tools")
			}
			return rt.save(r, "completed", r.conclusion(answer))
		}
	}
	r.Progress.Waiting = nil
	switch {
	case rt.Session.Ctx.Err() != nil:
		return rt.Interrupt(r)
	case parent.Err() != nil:
		return rt.save(r, "cancelled", r.withReceipts("任务已停止。"))
	case !r.Background && (ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded)):
		if r.PendingWrite != "" || errors.Is(err, ErrWriteUncertain) {
			r.Progress.Partial = true
			return rt.save(r, "failed", r.withReceipts("写入结果需要核实，后续步骤已停止。"))
		}
		r.Progress.PausedBy = "timeout"
		return rt.save(r, "interrupted", r.withReceipts("本次执行超时，已保存进度。"))
	case r.Background && errors.Is(err, context.DeadlineExceeded) && r.writeSummary() != "":
		r.Progress.Partial = true
		return rt.save(r, "failed", r.withReceipts("模型后续响应超时，请先核对执行回执。"))
	case ctx.Err() != nil:
		return rt.save(r, "failed", r.withReceipts("运行时间已到，请缩小任务范围。"))
	}
	// 只展示可信错误，框架包装的节点、参数和内部调用栈不进入历史。
	var provider *ai.ProviderError
	message := "无法完成任务，请检查模型连接或重新选择资料。"
	switch {
	case errors.As(err, &provider):
		message = provider.Error()
	case errors.Is(err, ErrWriteUncertain):
		r.Progress.Partial = true
		message = "后续步骤已停止。"
	case errors.Is(err, errSourceUpdated):
		receipt := r.writeSummary()
		if len(e.pending) > 0 {
			r.Progress.Partial = true
			receipt += "\n资料已经变化，后续步骤已停止。"
		}
		return rt.save(r, "completed", receipt)
	case errors.Is(err, ErrScope):
		message = ErrScope.Error()
	case errors.Is(err, ai.ErrAgentProtocol):
		message = ai.ErrAgentProtocol.Error()
	}
	return rt.save(r, "failed", r.withReceipts(message))
}

func (e *execution) runAgent(ctx context.Context) (string, error) {
	r := e.run
	if r.PendingWrite != "" {
		r.Progress.Partial = true
		return r.withReceipts("为避免重复操作，已停止后续步骤。"), nil
	}
	if err := e.registerWorkspace(); err != nil {
		return "", err
	}
	if len(r.Rounds) > 0 {
		// 旧版与新版共用 SQLite 检查点。将尚未执行的调用交还 ADK，避免重发模型请求。
		for i, call := range r.Rounds[len(r.Rounds)-1].Calls {
			if call.Result == "" {
				e.pending = r.Rounds[len(r.Rounds)-1].Calls[i:]
				break
			}
		}
	}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name: "OmniMail", Instruction: r.instruction(), Model: e,
		// 沿用主动执行时长和无进展检测，长任务无需额外的固定轮次限制。
		MaxIterations: math.MaxInt,
		ToolsConfig: adk.ToolsConfig{ToolsNodeConfig: compose.ToolsNodeConfig{
			Tools: e.tools(), ExecuteSequentially: true, UnknownToolsHandler: e.unknownTool,
		}},
		Middlewares:      []adk.AgentMiddleware{{BeforeChatModel: e.collectResults}},
		ModelRetryConfig: &adk.ModelRetryConfig{MaxRetries: 2, ShouldRetry: retryTransport},
	})
	if err != nil {
		return "", err
	}
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	events := runner.Query(ctx, ai.RedactOutgoingPrompt(r.Prompt))
	var answer string
	var interrupted bool
	for event, ok := events.Next(); ok; event, ok = events.Next() {
		if event.Err != nil {
			err = event.Err
		}
		if event.Action != nil && event.Action.Interrupted != nil {
			interrupted = true
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg := event.Output.MessageOutput.Message
			if msg != nil && msg.Role == schema.Assistant && len(msg.ToolCalls) == 0 {
				answer = msg.Content
			}
		}
	}
	if err == nil && (interrupted != (r.Progress.Waiting != nil) || !interrupted && answer == "") {
		err = ai.ErrAgentProtocol
	}
	return answer, err
}

func (rt Runtime) reserve(r *Run) error {
	r.record("model", "model_request", "started")
	r.Progress.Calls++
	return rt.save(r, "running", "")
}

// 工具按顺序执行，快照只公开已经校验的工具名。等待用户的时间不计入本轮用时。
func (r *Run) updateActivity(status string, now int64) {
	r.Progress.ActiveTool = ""
	if status != "running" {
		r.Progress.StartedAt = 0
		return
	}
	if r.Progress.StartedAt == 0 || r.Status != "running" {
		r.Progress.StartedAt = now - r.Elapsed.Milliseconds()
	}
	if len(r.Rounds) > 0 {
		for _, call := range r.Rounds[len(r.Rounds)-1].Calls {
			if call.Result == "" {
				if call.Rejection == "" {
					r.Progress.ActiveTool = call.Name
				}
				return
			}
		}
	}
}

func (rt Runtime) ask(ctx context.Context, cfg ai.ProviderConfig, in ai.AgentRequest, mode string) (ai.AgentResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if mode == "text" {
		in.Tools = nil
		in.Rounds = nil
	}
	result, err := ai.AgentStep(ctx, cfg, in)
	if err != nil && ctx.Err() == context.DeadlineExceeded {
		return result, ctx.Err()
	}
	return result, err
}
