package services

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/chatview"
	"omnimail/internal/syncer"
)

// LoadOlderMessages 按需向远端 IMAP 服务器回溯拉取指定账号与文件夹下更早的历史邮件。
func (s *MailService) LoadOlderMessages(accountID string, folder string, limit int) (syncer.LoadOlderResult, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return syncer.LoadOlderResult{}, err
	}
	if s.syncer == nil {
		return syncer.LoadOlderResult{}, apperr.New(apperr.CodeInternal, "邮件同步服务尚未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return s.syncer.LoadOlderMessages(ctx, strings.TrimSpace(accountID), strings.TrimSpace(folder), limit)
}

// BackfillChatContactHistory 按联系人邮箱（含别名）定向向远端补齐尚未入库的历史往来邮件。
func (s *MailService) BackfillChatContactHistory(peerKey string, accountIDs []string) (syncer.ContactBackfillResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return syncer.ContactBackfillResult{}, err
	}
	if s.syncer == nil {
		return syncer.ContactBackfillResult{}, apperr.New(apperr.CodeInternal, "邮件同步服务尚未初始化")
	}
	emails, err := chatview.ResolveConversationPeerEmails(sess.DB, strings.TrimSpace(peerKey))
	if err != nil {
		return syncer.ContactBackfillResult{}, err
	}
	if len(emails) == 0 {
		return syncer.ContactBackfillResult{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return s.syncer.BackfillContactHistory(ctx, emails, accountIDs)
}
