package omniagent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/compose"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
)

// 决定只在本次执行中有效。升级或等待期间授权内容发生变化时，重新展示实际请求。
type resolution struct {
	kind, detail, answer, version string
}

func (r *Run) automatic() bool {
	return !r.Background && r.Progress.ApprovalMode == "auto"
}

func (r *Run) confirm(ctx context.Context, kind, detail string) error {
	if kind != "request_input" && kind != "run_command" && r.automatic() {
		return nil
	}
	if r.Background && r.Access != "" {
		if kind == "read_selected_mail" {
			return nil
		}
		if d, ok := r.workspaceTools[kind]; ok && d.name != "send_draft" && (d.readOnly || r.Access == "write") {
			return nil
		}
	}
	d := r.resolved
	r.resolved = resolution{}
	if d.kind == kind && d.detail == detail {
		return nil
	}
	return r.pause(ctx, kind, detail)
}

func (r *Run) pause(ctx context.Context, kind, detail string) error {
	ttl := 5 * time.Minute
	if kind == "request_input" {
		ttl = 24 * time.Hour
	}
	r.Progress.Waiting = &agentharness.OmniDecision{Kind: kind, Detail: detail, ExpiresAt: time.Now().Add(ttl).UnixMilli()}
	return compose.Interrupt(ctx, kind)
}

func (rt Runtime) Resume(ctx context.Context, id string, seq int, action, value string) (*Run, error) {
	r, err := Load(rt.Session.DB, id)
	if err != nil || seq != r.Seq {
		return nil, ErrStale
	}
	return rt.resolve(ctx, r, action, value, "")
}

func (rt Runtime) resolve(ctx context.Context, r *Run, action, value, resumeID string) (*Run, error) {
	kind := "resume"
	if r.Status != "interrupted" || action != "resume" {
		pending := r.Progress.Waiting
		if pending == nil || r.Status != "waiting_input" && r.Status != "waiting_permission" {
			return nil, ErrStale
		}
		kind = pending.Kind
		if time.Now().UnixMilli() >= pending.ExpiresAt {
			r.Progress.Waiting = nil
			r.record("decision", kind, "expired")
			if err := rt.save(r, "cancelled", r.withReceipts("确认已过期，请重新提交任务。")); err != nil {
				return nil, err
			}
			return nil, errors.New("这次确认已过期，请重新提交任务")
		}
		switch action {
		case "answer":
			value = strings.TrimSpace(value)
			if pending.Kind != "request_input" || value == "" || !config.ValidAiText(value, 2000) {
				return nil, ErrStale
			}
			r.resolved.answer = value
		case "allow":
			if pending.Kind == "request_input" {
				return nil, ErrStale
			}
		case "deny":
			if pending.Kind == "model" || pending.Kind == "sensitive" {
				r.Progress.Waiting = nil
				r.record("decision", kind, "deny")
				return nil, rt.save(r, "cancelled", r.withReceipts("已取消本次请求。"))
			}
			// 将拒绝与本次待执行调用一起落盘，避免恢复期间重复询问。
			if r.Denied == nil {
				r.Denied = map[string]bool{}
			}
			r.Denied[r.decisionKey(kind)] = true
		default:
			return nil, ErrStale
		}
		if action != "deny" {
			r.resolved.kind, r.resolved.detail = kind, pending.Detail
			r.resolved.version = r.ApprovalVersion
		}
		r.ApprovalVersion = ""
	}
	if _, _, err := rt.settings(ctx, r); err != nil {
		if ctx.Err() == nil {
			_ = rt.Cancel(r.ID)
		}
		return nil, err
	}
	r.record("decision", kind, action)
	if kind == "resume" {
		if resumeID != "" {
			r.step.CallID = resumeID
		}
		if r.Progress.PausedBy == "timeout" || r.Elapsed >= MaxActive {
			r.Elapsed = 0
		}
		r.Progress.PausedBy = ""
	}
	r.Progress.Waiting = nil
	if err := rt.save(r, "running", ""); err != nil {
		return nil, err
	}
	return r, nil
}

func (rt Runtime) Cancel(id string) error {
	r, err := Load(rt.Session.DB, id)
	if err != nil {
		return err
	}
	switch r.Status {
	case "waiting_permission", "waiting_input", "interrupted", "running":
		r.record("decision", "stop", "cancelled")
		r.Progress.Waiting = nil
		return rt.save(r, "cancelled", r.withReceipts("任务已停止。"))
	}
	return nil
}

func (r *Run) record(category, name, status string) {
	r.step = &agentharness.ToolTraceItem{CallID: fmt.Sprintf("%s.%d", category, r.Seq+1), ToolName: name, Status: status}
}

func (r *Run) decisionKey(kind string) string {
	return fmt.Sprintf("decision:%d:%d:%s", len(r.Rounds), r.Progress.Tools, kind)
}

// 两个检索入口共用跳过决定。全部邮箱和单一邮箱有交集，其他独立邮箱仍可单独询问。
func (r *Run) skipOperation(name, key, account string) bool {
	if r.Denied[key] {
		return true
	}
	if name == "search_messages" || name == "search_mailbox" {
		const prefix = "search_messages:"
		account = strings.TrimSpace(account)
		key = prefix + digest(account)
		if r.Denied[key] || r.Denied[prefix+digest("")] {
			return true
		}
		if account == "" {
			for denied, skip := range r.Denied {
				if skip && strings.HasPrefix(denied, prefix) {
					return true
				}
			}
		}
	}
	if !r.Denied[r.decisionKey(name)] {
		return false
	}
	delete(r.Denied, r.decisionKey(name))
	r.Denied[key] = true
	return true
}
