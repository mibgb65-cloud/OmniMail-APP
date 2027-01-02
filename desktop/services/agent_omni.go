package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/automation"
	"omnimail/internal/events"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

func (s *AgentService) omni(sess *profilemgr.Session) omniagent.Runtime {
	rt := omniagent.Runtime{Catalog: s.automationCatalog, Session: sess, WorkspaceReads: &s.omniReads}
	if s.mcpMgr != nil {
		rt.Workspace = s.mcpMgr
		rt.ReadFile = func(ctx context.Context, kind, id, account, version string) (string, string, error) {
			return s.mcpMgr.ReadOmniMaterial(ctx, sess, kind, id, account, version)
		}
	}
	lastTrace := ""
	rt.Notify = func(r *omniagent.Run, text string) {
		if r.Background && r.Status != "running" && sess.Ctx.Err() == nil {
			defer s.wakeAutomations(sess.DB)
		}
		if s.bus == nil || sess.Ctx.Err() != nil {
			return
		}
		if r.Background && r.Status != "running" {
			s.bus.Emit(events.AgentAutomation, map[string]string{"profileId": sess.Meta.ID, "status": automation.TurnStatus(sess.DB, r.ID, r.Status), "turnId": r.ID, "sessionId": r.Session})
		}
		p := r.Progress
		p.Proposals = append([]agentharness.OmniProposal(nil), p.Proposals...)
		p.Trace = append([]agentharness.ToolTraceItem(nil), r.Traces...)
		if n := len(p.Trace); n > 0 && p.Trace[n-1].CallID != lastTrace {
			trace := p.Trace[n-1]
			lastTrace = trace.CallID
			s.bus.Emit(events.AgentActivity, events.AgentActivityPayload{
				ProfileID: sess.Meta.ID, SessionID: r.Session, TurnID: r.ID, CallID: trace.CallID,
				Tool: trace.ToolName, Status: trace.Status,
				StartedAt: time.Now().UnixMilli() - trace.DurationMs, DurationMs: trace.DurationMs,
			})
		}
		p.Sources = append([]agentharness.OmniSource(nil), p.Sources...)
		p.Replies = append([]agentharness.OmniReply(nil), p.Replies...)
		s.bus.Emit(events.AgentTurnDelta, events.AgentTurnDeltaPayload{ProfileID: sess.Meta.ID, SessionID: r.Session, TurnID: r.ID, Engine: "omni", Status: r.Status, ContentSnapshot: &text, Progress: agentharness.CodexProgress{Omni: &p}})
	}
	return rt
}

func (s *AgentService) sendOmni(ctx context.Context, sess *profilemgr.Session, req SendAgentTurnRequest, prompt string) (SendAgentTurnResponse, error) {
	var out SendAgentTurnResponse
	ag := agentharness.AgentSessionDTO{Title: agentharness.DeriveSessionTitle(prompt)}
	var err error
	if req.SessionID != "" {
		ag, err = agentharness.GetSession(sess.DB, req.SessionID)
		if err != nil {
			return out, err
		}
		if ag.Title == "新建智能体会话" && ag.AutomationID == "" {
			ag.Title = agentharness.DeriveSessionTitle(prompt)
		}
	}
	in := omniagent.Request{Session: ag, Submission: req.SubmissionID, Model: req.Model, Effort: req.Effort, Prompt: prompt, IncludeChat: req.IncludeChat}
	skill := strings.TrimPrefix(req.SkillID, "/")
	switch skill {
	case "", "schedule", "triage", "batch-draft", "reply-with-library":
		in.Skill = skill
	case "reply-with-kb":
		in.Skill = "reply-with-library"
	default:
		return out, errors.New("请选择 Omni AI 支持的邮件技能")
	}
	if err = bindOmniWorkspace(&in, req, sess.Meta.ID); err != nil {
		return out, err
	}
	rt := s.omni(sess)
	submitted, err := rt.Begin(ctx, in)
	if err != nil {
		return out, err
	}
	if submitted.New {
		s.launchOmni(rt, submitted.Run)
	} else if submitted.Assistant.Status == "running" && !s.restoreActivePreview(sess, &submitted.Assistant) {
		r := submitted.Run
		submitted.User, submitted.Assistant, err = agentharness.GetTurnPair(sess.DB, r.Session, r.UserID, r.ID)
		if err != nil {
			return out, err
		}
	}
	return SendAgentTurnResponse{Session: submitted.Session, UserTurn: submitted.User, AssistantTurn: submitted.Assistant}, nil
}

func (s *AgentService) launchOmni(rt omniagent.Runtime, r *omniagent.Run) {
	ctx, cancel := context.WithCancel(rt.Session.Ctx)
	done := s.trackTurn(rt.Session.Meta.ID, r.Session, r.ID, cancel)
	// 挂起和终态通知发出前释放内存句柄，让界面可以立即确认或继续队列。
	notify := rt.Notify
	rt.Notify = func(run *omniagent.Run, text string) {
		if run.Status != "running" || ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		control := s.controls[run.ID]
		if control.done != done {
			s.mu.Unlock()
			return
		}
		control.preview = omniPreview{run.Progress.Seq, run.Progress.StreamSeq, text}
		s.controls[run.ID] = control
		s.mu.Unlock()
		notify(run, text)
	}
	go func() {
		defer cancel()
		err := rt.Execute(ctx, r)
		s.mu.Lock()
		close(done)
		// 锁定后立即解锁并继续时，同一条消息可能已启动新的执行。
		if s.controls[r.ID].done != done {
			s.mu.Unlock()
			return
		}
		delete(s.turnCancels, r.ID)
		delete(s.controls, r.ID)
		delete(s.traceBufs, r.ID)
		s.mu.Unlock()
		if rt.Session.Ctx.Err() != nil {
			return
		}
		if err != nil {
			current, e := omniagent.Load(rt.Session.DB, r.ID)
			if e != nil {
				return
			}
			if current.Status == "running" {
				_ = s.omni(rt.Session).Interrupt(current)
				return
			}
			r = current
		}
		var text string
		if rt.Session.DB.QueryRow(`SELECT a.content FROM agent_turns a JOIN omni_runs r ON a.id=r.id WHERE r.id=? AND r.seq=?`, r.ID, r.Seq).Scan(&text) == nil {
			notify(r, text)
		}
	}()
}

func (s *AgentService) ResolveRunDecision(ctx context.Context, id string, seq int, action, value string) error {
	s.submitMu.Lock()
	defer s.submitMu.Unlock()
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	s.recoverLocked(sess)
	rt := s.omni(sess)
	s.mu.Lock()
	active := s.turnCancels[id] != nil
	s.mu.Unlock()
	if active {
		return omniagent.ErrBusy
	}
	r, err := rt.Resume(ctx, id, seq, action, value)
	if err == nil && r != nil {
		s.launchOmni(rt, r)
	}
	return err
}

func (s *AgentService) TestOmniTools(ctx context.Context) (string, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	return s.omni(sess).TestModel(ctx)
}
