package omniagent

import (
	"context"
	"errors"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"omnimail/internal/ai"
)

// 只有服务明确拒绝流式或工具，以及初次探测需要补充所选原文时，才重走出站授权。
var errRetryMode = errors.New("按已检测的模型能力重试")

func retryTransport(_ context.Context, attempt *adk.RetryContext) *adk.RetryDecision {
	return &adk.RetryDecision{Retry: errors.Is(attempt.Err, errRetryMode)}
}

// 界面仍实时接收通过共享检查的增量正文。ADK 只能收到传输完整并经过校验的工具轮次。
func (e *execution) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	m, err := e.Generate(ctx, input, opts...)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{m}), nil
}

func (e *execution) generateOnce(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	r := e.run
	r.Elapsed = time.Since(e.started)
	s, cfg, err := e.settings(ctx, r)
	if err != nil {
		return nil, err
	}
	if r.Sensitive && !r.SensitiveApproved {
		detail := "选中的邮件包含敏感信息，允许隐藏敏感信息后提供给 " + modelLabel(cfg) + "？"
		if err = r.confirm(ctx, "sensitive", detail); err != nil {
			return nil, err
		}
		r.SensitiveApproved = true
	}
	if r.Excluded {
		return schema.AssistantMessage("未满足语义筛选条件，已跳过。", nil), nil
	}
	if len(e.pending) > 0 {
		// 恢复时先撤回过期片段提供的引用资格，再执行同批待处理的预览。
		if err := e.restoreReads(ctx, r, s); err != nil {
			return nil, err
		}
		return toolMessage(e.pending), nil
	}
	if r.reusedAutomationPreviews() {
		return schema.AssistantMessage("自动化建议已生成，请在下方卡片中核对并确认。", nil), nil
	}
	if r.AskingMail {
		return schema.AssistantMessage("已跳过邮件选择。", nil), nil
	}
	if r.needsMailChoice() {
		return e.askMailChoice()
	}
	confirmModel := s.AiRequireConfirmEachTime && !r.automatic() && r.Access == ""
	if confirmModel {
		if err = r.confirm(ctx, "model", r.outboundDetail(s, cfg)); err != nil {
			return nil, err
		}
	}
	if r.Semantic != "" {
		if err = e.filterMail(ctx, s, cfg); err != nil {
			return nil, err
		}
		if r.Excluded {
			return schema.AssistantMessage("未满足语义筛选条件，已跳过。", nil), nil
		}
		if confirmModel {
			return nil, r.pause(ctx, "model", r.outboundDetail(s, cfg))
		}
	}
	if !r.Prepared {
		before := r.Progress.Calls
		if err = e.prepare(ctx, r, s, cfg); err != nil {
			return nil, err
		}
		if confirmModel && r.Progress.Calls != before {
			return nil, r.pause(ctx, "model", r.outboundDetail(s, cfg))
		}
	}
	input, err := e.request(ctx, r, s, messages)
	if err != nil {
		return nil, err
	}
	input.System += r.automationProgress()
	if r.ReviewAnswer {
		input.System += reviewInstruction
	} else if r.Progress.Mode != "text" {
		input.Tools, err = providerTools(model.GetCommonOptions(nil, opts...).Tools)
		if err != nil {
			return nil, err
		}
	}
	if _, _, err = e.settings(ctx, r); err != nil {
		return nil, err
	}
	if err = e.reserve(r); err != nil {
		return nil, err
	}
	result, err := e.askForReply(ctx, r, cfg, input)
	if r.ReviewAnswer && errors.Is(err, ai.ErrAgentProtocol) {
		return schema.AssistantMessage(r.unverifiedAnswer(), nil), nil
	}
	if errors.Is(err, ai.ErrUnsupportedStream) && !r.NoStream {
		r.NoStream = true
		return nil, errRetryMode
	}
	if errors.Is(err, ai.ErrUnsupportedTools) && len(r.Rounds) == 0 && r.Progress.Mode != "text" {
		r.Progress.Mode = "text"
		if err = setMode(e.Session.DB, r.Target, "text"); err != nil {
			return nil, err
		}
		return nil, errRetryMode
	}
	if err != nil {
		return nil, err
	}
	if _, _, err = e.settings(ctx, r); err != nil {
		return nil, err
	}
	r.Elapsed = time.Since(e.started)
	r.Progress.Tokens += max(0, result.Tokens)
	if len(result.Calls) == 0 {
		if len(r.Rounds) == 0 && r.Progress.Mode == "unknown" && r.hasTextSources() {
			r.Progress.Mode = "text"
			return nil, errRetryMode
		}
		if r.claimsWrite(result.Text) && r.canReviewRead() {
			return nil, errReviewAnswer
		}
		return schema.AssistantMessage(result.Text, nil), nil
	}
	if r.ReviewAnswer {
		return schema.AssistantMessage(r.unverifiedAnswer(), nil), nil
	}
	r.sanitizeCalls(&result)
	if e.conflictingMailTarget(r, result.Calls) {
		return e.askMailChoice()
	}
	if e.stalledLookup(result) && r.canReviewRead() {
		return nil, errReviewAnswer
	}
	if r.stalledSearch(result) {
		r.Progress.Partial = true
		return schema.AssistantMessage(r.searchSummary(), nil), nil
	}
	if e.repeated(r, result) {
		r.Progress.Partial = true
		if invalidCalls(result.Calls) && r.canReviewRead() {
			return nil, errReviewAnswer
		}
		return schema.AssistantMessage(stalledCalls(result), nil), nil
	}
	return e.queueTools(result)
}

// 每轮只消费 ADK 本批回填的消息。恢复后的首批可能只包含上次暂停时尚未执行的调用。
func (e *execution) collectResults(_ context.Context, state *adk.ChatModelAgentState) error {
	messages := state.Messages
	if len(messages) == 2 {
		return nil
	}
	r := e.run
	if len(messages) < 4 || len(r.Rounds) == 0 || len(e.pending) != 0 {
		return ai.ErrAgentProtocol
	}
	calls := r.Rounds[len(r.Rounds)-1].Calls
	results := messages[3:]
	if len(results) > len(calls) || len(messages[2].ToolCalls) != len(results) {
		return ai.ErrAgentProtocol
	}
	calls = calls[len(calls)-len(results):]
	for i, msg := range results {
		call := &calls[i]
		if msg.Role != schema.Tool || msg.ToolCallID != call.ID || msg.ToolName != call.Name || msg.Content == "" {
			return ai.ErrAgentProtocol
		}
		if call.Result == retiredRead {
			continue
		}
		if read, ok := r.Reads[r.Progress.Tools-len(results)+i]; ok && digest(msg.Content) != read.Hash {
			return ErrScope
		}
		call.Result = msg.Content
	}
	// 原生续接及体积裁剪由 toolContext 处理，释放 ADK 中的临时正文。
	state.Messages = messages[:2:2]
	return nil
}
