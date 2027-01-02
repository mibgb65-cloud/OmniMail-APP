package omniagent

import (
	"context"
	"errors"

	"omnimail/internal/ai"
	"omnimail/internal/automation"
)

// 只在末轮模型不可用且本回合所有邮件均有成功投递回执时，用本地结果收尾。
// 仍经过正常的权限复核与本地动作队列，不重新执行工具。
func (rt Runtime) finishSentOnTimeout(ctx context.Context, r *Run, cause error) bool {
	var provider *ai.ProviderError
	unavailable := errors.Is(cause, context.DeadlineExceeded) || errors.As(cause, &provider) && provider.RunStatus == "unavailable"
	if !unavailable || ctx.Err() != nil || !r.canFinishSend() {
		return false
	}
	record, err := automation.SessionRun(ctx, rt.Session.DB, r.Session)
	if err != nil || record == nil || record.TurnID != r.ID || len(record.Receipts) == 0 {
		return false
	}
	for _, item := range record.Receipts {
		if item.State != "sent" || item.JobID == "" {
			return false
		}
	}
	r.Progress.Partial = true
	r.Traces[len(r.Traces)-1].Summary = "已核实发件箱的发送成功回执。模型未返回后续答复，请核对其他操作"
	return true
}

func (r *Run) canFinishSend() bool {
	if !r.Background || r.Access != "write" || r.Trial || r.PendingWrite != "" || r.Progress.Waiting != nil || r.Progress.Partial || len(r.Traces) == 0 || len(r.Rounds) == 0 {
		return false
	}
	if r.Traces[len(r.Traces)-1].ToolName != "send_draft" {
		return false
	}
	for _, trace := range r.Traces {
		if trace.Status != "allowed" {
			return false
		}
	}
	for _, call := range r.Rounds[len(r.Rounds)-1].Calls {
		if call.Result == "" {
			return false
		}
	}
	return true
}
