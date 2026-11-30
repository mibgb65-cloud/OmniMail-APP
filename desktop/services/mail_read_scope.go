package services

import (
	"omnimail/internal/apperr"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
	"strings"
)

func AttachToastCleaner(s *MailService, fn func(string)) { s.clearPending = fn }
func (s *MailService) CountUnreadInScope(scope search.MarkAllReadScope) (int, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return 0, err
	}
	return syncer.CountUnreadInScope(sess.DB, scope)
}
func (s *MailService) MarkAllRead(scope search.MarkAllReadScope) (search.MarkAllReadResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return search.MarkAllReadResult{}, err
	}
	if scope.ProfileID != "" && scope.ProfileID != sess.Meta.ID {
		return search.MarkAllReadResult{}, apperr.New(apperr.CodeInvalidInput, "工作空间已切换，请重新选择范围")
	}
	r, accounts, err := syncer.MarkAllReadLocalAndQueue(sess.DB, scope)
	if err != nil {
		return r, err
	}
	if s.clearPending != nil {
		if scope.AccountID != "" {
			s.clearPending(strings.TrimSpace(scope.AccountID))
		} else if scope.LabelID == "" && scope.View == nil && scope.MailIDs == nil && (scope.Folder == "" || scope.Folder == "inbox" || scope.Folder == "all") {
			s.clearPending("")
		}
	}
	if r.UpdatedCount > 0 {
		s.kickSyncAndEmitDelta(sess, accounts, r.MailIDs, nil)
	}
	return r, nil
}
