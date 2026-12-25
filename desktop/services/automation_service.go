package services

import (
	"time"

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

func (s *AgentService) SaveAutomation(profileID string, t automation.Task) (automation.Task, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return automation.Task{}, err
	}
	if t.Engine == "omni" && t.Enabled && t.UsesAgent() {
		t.ModelTarget, t.ScopeVersion, err = omniagent.AutomationTarget(sess)
		if err != nil {
			return automation.Task{}, err
		}
	}
	saved, err := automation.Save(sess.Ctx, sess.DB, t, time.Now())
	if err == nil {
		s.wakeAutomations(sess.DB)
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
