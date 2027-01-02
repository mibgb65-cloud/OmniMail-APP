package services

import (
	"fmt"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/automation"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

func (s *AgentService) startOmniAutomation(sess *profilemgr.Session, job *automation.Job) error {
	req := omniagent.Request{Session: job.Session, Submission: fmt.Sprintf("background-%d", job.ID), Prompt: job.Prompt,
		Automatic: &omniagent.Automatic{Session: job.Session.ID, Turn: job.TurnID, User: job.UserID, Target: job.Target, Revision: job.Revision}}
	req.Automatic.Options, req.Automatic.Trial = job.Options, job.Trial
	if job.Options != nil {
		req.Effort = job.Options.Effort
	}
	if job.Workflow != nil {
		req.Automatic.Semantic = job.Workflow.Semantic
	}
	for _, ref := range job.Refs {
		req.Sources = append(req.Sources, omniagent.Source{Kind: ref.Kind, ID: ref.ID, Account: ref.Account})
	}
	rt := s.omni(sess)
	submitted, err := rt.Begin(sess.Ctx, req)
	if err != nil {
		_ = agentharness.UpdateTurnOutcome(sess.DB, job.TurnID, "请检查模型、资料和共享设置后重新保存自动化任务。", "", nil, "failed")
		s.emitAutomation(sess, "failed", job)
		return automation.Finish(sess.Ctx, sess.DB, job.ID, "failed", err)
	}
	if submitted.New {
		s.emitAutomation(sess, "running", job)
		s.launchOmni(rt, submitted.Run)
	}
	return nil
}

func (s *AgentService) failAutomation(sess *profilemgr.Session, job *automation.Job, reason string) error {
	_ = agentharness.UpdateTurnOutcome(sess.DB, job.TurnID, reason, "", nil, "failed")
	err := automation.Finish(sess.Ctx, sess.DB, job.ID, "failed", nil)
	s.emitAutomation(sess, "failed", job)
	return err
}

func (s *AgentService) waitAutomationClose(sess *profilemgr.Session) {
	s.mu.Lock()
	done := s.automationDone
	if s.automationDB != sess.DB {
		done = nil
	}
	s.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
}
