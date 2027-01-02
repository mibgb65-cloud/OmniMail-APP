package services

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/automation"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

type AutomationsDTO struct {
	Tasks []automation.Task `json:"tasks"`
	Runs  []automation.Run  `json:"runs"`
}

func (s *AgentService) automationSession(profileID string) (*profilemgr.Session, error) {
	sess, active, locked := s.mgr.InspectActiveState()
	if sess == nil || locked || active != profileID || sess.Ctx.Err() != nil {
		return nil, apperr.New(apperr.CodeMcpProfileInactive, "请切换到任务所属工作空间并解锁")
	}
	return sess, nil
}

func (s *AgentService) ListAutomations(profileID string) (AutomationsDTO, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return AutomationsDTO{}, err
	}
	tasks, err := automation.List(sess.Ctx, sess.DB)
	if err != nil {
		return AutomationsDTO{}, err
	}
	runs, err := automation.History(sess.Ctx, sess.DB)
	return AutomationsDTO{Tasks: tasks, Runs: runs}, err
}

func (s *AgentService) AutomationHistory(profileID, taskID string, before int64) ([]automation.Run, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return nil, err
	}
	return automation.HistoryPage(sess.Ctx, sess.DB, taskID, before)
}

func (s *AgentService) OpenAutomationRun(profileID string, id int64, engine string) (agentharness.AgentSessionDTO, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return agentharness.AgentSessionDTO{}, err
	}
	if engine != "omni" && s.drivers[engine] == nil {
		return agentharness.AgentSessionDTO{}, apperr.New(apperr.CodeInvalidInput, "请选择可用的智能体")
	}
	return automation.OpenRun(sess.Ctx, sess.DB, id, engine)
}

func (s *AgentService) AutomationSessionRun(profileID, session string) (*automation.Run, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return nil, err
	}
	return automation.SessionRun(sess.Ctx, sess.DB, session)
}

func (s *AgentService) ManageAutomation(profileID, id string, revision int, operation string, runID int64) error {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return err
	}
	if err = automation.Manage(sess.Ctx, sess.DB, id, revision, operation, runID, time.Now()); err == nil {
		s.wakeAutomations(sess.DB)
		s.emitAutomation(sess, "updated", &automation.Job{})
	}
	return err
}

func (s *AgentService) SaveAutomation(profileID string, t automation.Task) (automation.Task, error) {
	return s.saveAutomation(profileID, t, automation.Save)
}

func (s *AgentService) SaveAutomationTrial(profileID string, t automation.Task) (automation.Task, error) {
	return s.saveAutomation(profileID, t, automation.SaveTrial)
}

func (s *AgentService) saveAutomation(profileID string, t automation.Task, save func(context.Context, *sql.DB, automation.Task, time.Time) (automation.Task, error)) (automation.Task, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return automation.Task{}, err
	}
	if t.Engine == "omni" && t.UsesAgent() {
		err = omniagent.BindAutomation(sess.Ctx, sess, &t)
		if err != nil {
			return automation.Task{}, err
		}
	}
	saved, err := save(sess.Ctx, sess.DB, t, time.Now())
	if err == nil {
		s.wakeAutomations(sess.DB)
		s.emitAutomation(sess, "updated", &automation.Job{})
	}
	return saved, err
}

func (s *AgentService) DeleteAutomation(profileID, id string, revision int) error {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return err
	}
	return automation.Delete(sess.Ctx, sess.DB, id, revision)
}

func (s *AgentService) RunAutomationNow(profileID, id string, revision int) error {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return err
	}
	if err = automation.RunNow(sess.Ctx, sess.DB, id, revision, time.Now().UnixMilli()); err != nil {
		return err
	}
	s.wakeAutomations(sess.DB)
	return nil
}
