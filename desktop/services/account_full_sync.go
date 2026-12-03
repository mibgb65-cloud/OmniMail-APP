package services

import (
	"context"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/syncer"
)

type SyncDriver interface {
	RefreshUnreadCount()
	StartAccount(accountID string)
	StopAccount(accountID string)
	TriggerSync(accountID string) error
	ReconnectSync(accountID string) error
	LoadOlderMessages(ctx context.Context, accountID string, folder string, limit int) (syncer.LoadOlderResult, error)
	GetFullSyncStates() ([]syncer.FullSyncStateDTO, error)
	StartFullHistorySync(accountID string, includeJunk bool) ([]syncer.FullSyncStateDTO, error)
	PauseFullHistorySync(accountID string) ([]syncer.FullSyncStateDTO, error)
	CancelFullHistorySync(accountID string) ([]syncer.FullSyncStateDTO, error)
	BackfillContactHistory(ctx context.Context, peerEmails []string, accountIDs []string) (syncer.ContactBackfillResult, error)
}

func (s *AccountService) GetFullSyncStates() ([]syncer.FullSyncStateDTO, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return nil, err
	}
	if s.syncer == nil {
		return []syncer.FullSyncStateDTO{}, nil
	}
	return s.syncer.GetFullSyncStates()
}

func (s *AccountService) StartFullHistorySync(accountID string, includeJunk bool) ([]syncer.FullSyncStateDTO, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return nil, err
	}
	if s.syncer == nil {
		return nil, apperr.New(apperr.CodeInternal, "邮件同步服务尚未初始化")
	}
	return s.syncer.StartFullHistorySync(strings.TrimSpace(accountID), includeJunk)
}

func (s *AccountService) PauseFullHistorySync(accountID string) ([]syncer.FullSyncStateDTO, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return nil, err
	}
	if s.syncer == nil {
		return nil, apperr.New(apperr.CodeInternal, "邮件同步服务尚未初始化")
	}
	return s.syncer.PauseFullHistorySync(strings.TrimSpace(accountID))
}

func (s *AccountService) CancelFullHistorySync(accountID string) ([]syncer.FullSyncStateDTO, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return nil, err
	}
	if s.syncer == nil {
		return nil, apperr.New(apperr.CodeInternal, "邮件同步服务尚未初始化")
	}
	return s.syncer.CancelFullHistorySync(strings.TrimSpace(accountID))
}
