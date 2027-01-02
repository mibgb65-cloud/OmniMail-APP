package services

import (
	"time"

	"omnimail/internal/automation"
	"omnimail/internal/events"
	"omnimail/internal/followup"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

func AttachAutomationActions(s *AgentService, sync SyncDriver, toast func(*profilemgr.Session, string, string, string)) {
	s.automationSync, s.automationToast = sync, toast
}

func (s *AgentService) publishActions(sess *profilemgr.Session, j *automation.Job) {
	if sess.Ctx.Err() != nil {
		return
	}
	s.emitAutomation(sess, j.Status, j)
	if j.Status != "completed" {
		return
	}
	if len(j.FiledMailIDs) > 0 && s.filedMail != nil {
		s.filedMail(sess, j.AccountID, j.FilingTarget, j.FiledMailIDs)
	}
	if j.Notification != "" && s.automationToast != nil {
		s.automationToast(sess, j.AccountID, j.MailID, j.Notification)
	}
	if len(j.MailIDs) > 0 && j.ChangedMail {
		if s.automationSync != nil {
			s.automationSync.RefreshUnreadCount()
			_ = s.automationSync.TriggerSync("")
		}
		if s.bus != nil {
			counts, _ := search.GetFolderCounts(sess.DB, "")
			s.bus.Emit(events.MailDelta, events.MailDeltaPayload{UpdatedIDs: j.MailIDs, FolderCounts: counts.Counts})
		}
	}
	if s.bus != nil && j.Calendar {
		s.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{ProfileID: sess.Meta.ID, AccountID: j.AccountID, MessageID: j.MailID})
	}
	if s.bus != nil && j.Reminder {
		s.bus.Emit(events.ReplyReminder, followup.Due{ProfileID: sess.Meta.ID, AccountID: j.AccountID, MailID: j.MailID})
	}
}

func (s *AgentService) PreviewAutomation(profileID string, w automation.Workflow) (automation.PreviewResult, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return automation.PreviewResult{}, err
	}
	return automation.Preview(sess.Ctx, sess.DB, w, time.Now())
}

func (s *AgentService) CancelPendingAutomation(profileID string, runID int64) error {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return err
	}
	return automation.CancelPending(sess.Ctx, sess.DB, runID)
}

func (s *AgentService) RunAutomationSelection(profileID, id string, revision int, ids []string) (int, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return 0, err
	}
	count, err := automation.RunSelection(sess.Ctx, sess.DB, id, revision, ids, "", time.Now())
	if err == nil {
		s.wakeAutomations(sess.DB)
	}
	return count, err
}

func (s *AgentService) RunAutomationView(profileID, id string, revision int, view search.MailSearchQuery, threadMail string) (int, error) {
	sess, err := s.automationSession(profileID)
	if err != nil {
		return 0, err
	}
	count, err := automation.RunView(sess.Ctx, sess.DB, id, revision, view, threadMail, time.Now())
	if err == nil {
		s.wakeAutomations(sess.DB)
	}
	return count, err
}
