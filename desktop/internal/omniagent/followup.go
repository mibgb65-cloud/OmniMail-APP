package omniagent

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
)

// 追问只保留同一会话的任务指针和编号对应关系，不复制旧答案或临时授权的正文。
type mailFollowup struct {
	Single         *bool             `json:",omitempty"`
	Clarified      bool              `json:",omitempty"`
	Related        []mailContextTurn `json:",omitempty"`
	LastFocus      []string          `json:",omitempty"`
	LastID, GoalID string
	Account        string
	Page           *searchPage `json:",omitempty"`
	Refs           []string
	Focus          []string `json:",omitempty"`
	Legacy         bool
}

func (r *Run) followupReadOnly() bool {
	return r.Followup != nil && (r.Followup.Legacy || isContinue(r.Prompt))
}

func (rt Runtime) previousTask(ctx context.Context, in *Request, r *Run, s config.AppSettings) error {
	var id, old, status string
	var background bool
	err := rt.Session.DB.QueryRowContext(ctx, `SELECT id,target,status,coalesce(json_extract(checkpoint,'$.Background'),0) FROM omni_runs
 WHERE session_id=? ORDER BY rowid DESC LIMIT 1`, in.Session.ID).Scan(&id, &old, &status, &background)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if old != "" && old != r.Target {
		return errors.New("模型或服务已切换，请新建会话")
	}
	if background || !s.OmniMemory || in.Skill != "" || in.Automatic != nil || rt.Workspace == nil {
		return nil
	}
	if !isContinue(in.Prompt) {
		// 新话题只声明可用的能力，等模型判断需要承接且用户授权后再取资料。
		if status == "completed" {
			r.RecallID = id
			r.AutoMail = in.AutoSelected && !in.IncludeChat
		}
		return nil
	}
	if status != "completed" && status != "failed" {
		return nil
	}
	prior, err := Load(rt.Session.DB, id)
	if err != nil {
		return err
	}
	// 旧版的续接可能误读当时选中的原信。仅允许回到紧邻的失败查询。
	if isContinue(prior.Prompt) && prior.Followup == nil && len(prior.Extra) == 0 && prior.onlyReadSelection() {
		var failedID string
		err = rt.Session.DB.QueryRowContext(ctx, `SELECT id FROM omni_runs WHERE session_id=?
 ORDER BY rowid DESC LIMIT 1 OFFSET 1`, in.Session.ID).Scan(&failedID)
		if err == nil {
			failed, loadErr := Load(rt.Session.DB, failedID)
			if loadErr == nil && failed.Status == "failed" {
				prior = failed
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	if !prior.hasMailContext() {
		return nil
	}
	if in.AutoSelected && !in.IncludeChat {
		in.Sources, in.WorkspaceSnapshot = nil, nil
	}
	r.RecallID = prior.ID
	return nil
}

func (r *Run) hasMailContext() bool {
	if r.Followup != nil || len(r.Extra) > 0 || r.OpenedRef != "" {
		return true
	}
	for _, step := range r.Traces {
		if step.Status == "allowed" && (step.ToolName == "search_messages" || step.ToolName == "search_mailbox") {
			return true
		}
	}
	for _, item := range r.Progress.Sources {
		if item.Kind == "mail" && item.Read {
			return true
		}
	}
	return false
}

func (r *Run) onlyReadSelection() bool {
	for _, step := range r.Traces {
		if step.ToolName != "read_selected_mail" && step.ToolName != "get_workspace_context" && step.ToolName != "get_message" {
			return false
		}
	}
	return true
}

// 提交时自动关联最近任务；失败时恢复原状态，避免留下半成品上下文。
func (rt Runtime) attachFollowup(ctx context.Context, r *Run, s config.AppSettings) error {
	saved := *r
	if err := rt.linkMailRefs(ctx, r, s); err != nil {
		*r = saved
		return err
	}
	return nil
}

func (rt Runtime) linkMailRefs(ctx context.Context, r *Run, s config.AppSettings) error {
	prior, err := rt.priorMail(ctx, r, r.RecallID)
	if err != nil {
		return err
	}
	f := &mailFollowup{Legacy: prior.Status == "failed"}
	prior, focus, err := rt.focusMail(ctx, r, prior, s, f)
	if err != nil {
		return err
	}
	// 最近的具体要求决定当前任务，续页条件由独立的检索游标保留。
	f.GoalID, f.Page = f.LastID, rt.savedPage(prior)
	if f.Page != nil {
		f.Account = f.Page.Account
	} else if len(prior.Sources) == 1 && len(prior.Extra) == 0 {
		f.Account = prior.Sources[0].Account
	}
	if len(r.Sources) > 0 && !r.AutoMail {
		f.Page = nil
		for _, item := range r.Progress.Sources {
			if item.Kind == "mail" {
				f.Focus = append(f.Focus, item.Ref)
			}
		}
		single := len(f.Focus) == 1
		f.Single = &single
	}
	r.Followup = f
	if f.Legacy {
		r.Private = true
	}
	// 优先分配原检索结果的编号，再将读过的已选邮件补在后面。
	sources := prior.Progress.Sources
	ordered := append([]agentharness.OmniSource(nil), sources[len(prior.Sources):]...)
	ordered = append(ordered, sources[:len(prior.Sources)]...)
	for _, item := range ordered {
		src, ok := prior.mailByRef(item.Ref)
		if !ok || src.Sensitive {
			continue
		}
		if strings.HasPrefix(item.Ref, "M") {
			if !item.Read && prior.MatchedAt[item.Ref] == 0 && item.Ref != prior.OpenedRef && !prior.confirmedRef(item.Ref) {
				continue
			}
			prior.applyMatch(&src, item.Ref)
			if prior.History {
				src, err = pinSource(ctx, rt.Session.DB, rt.Session.ProfileDir, s, src, false)
				if err != nil {
					return err
				}
			}
		}
		ref := r.mailRef(src)
		if ref == "" {
			ref = r.addMailSource(rt, src)
		}
		f.Refs = append(f.Refs, item.Ref+refSeparator+ref)
		if focus[item.Ref] {
			f.Focus = append(f.Focus, ref)
			if f.Page == nil && len(focus) == 1 {
				f.Account = src.Account
			}
		}
	}
	if len(f.Focus) < len(focus) {
		// 一个请求同时提到了有效和失效编号时，不能只操作剩下的邮件。
		f.Focus = nil
	}
	rt.linkQuestions(ctx, r, prior)
	return nil
}
