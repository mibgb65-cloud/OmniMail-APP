package services

import (
	"context"
	"strings"

	"omnimail/internal/chatview"
)

func (s *MailService) ResolveMailConversation(ctx context.Context, mailID string) (chatview.MailConversationAnchor, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return chatview.MailConversationAnchor{}, err
	}
	return chatview.ResolveMailConversation(ctx, sess.DB, mailID)
}

func (s *MailService) ListChatConversations(query chatview.ChatConversationQuery) (chatview.ChatConversationListDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return chatview.ChatConversationListDTO{}, err
	}
	return chatview.ListConversations(sess.DB, query)
}

func (s *MailService) GetChatConversation(peerKey string, accountIDs []string) (chatview.ChatConversationDetailDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return chatview.ChatConversationDetailDTO{}, err
	}
	cfg, cfgErr := s.mgr.GetAppSettings()
	return chatview.GetConversationDetail(sess.DB, strings.TrimSpace(peerKey), accountIDs, cfgErr != nil || cfg.BlockRemoteImages)
}

func (s *MailService) GetChatConversationPage(query chatview.ChatConversationPageQuery) (chatview.ChatBubblePageDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return chatview.ChatBubblePageDTO{}, err
	}
	cfg, cfgErr := s.mgr.GetAppSettings()
	return chatview.GetConversationPage(sess.DB, query, cfgErr != nil || cfg.BlockRemoteImages)
}

func (s *MailService) GetChatBubbleHTML(mailID string) (chatview.ChatBubbleHTMLDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return chatview.ChatBubbleHTMLDTO{}, err
	}
	cfg, cfgErr := s.mgr.GetAppSettings()
	return chatview.GetBubbleHTML(sess.DB, mailID, cfgErr != nil || cfg.BlockRemoteImages)
}

func (s *MailService) MarkChatConversationRead(peerKey string, accountIDs []string) ([]string, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	ids, err := chatview.CollectUnreadMailIDs(sess.DB, strings.TrimSpace(peerKey), accountIDs)
	if err != nil || len(ids) == 0 {
		return ids, err
	}
	if err := s.MarkRead(ids, true); err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *MailService) BindChatContactAlias(contactID, aliasEmail string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return chatview.BindContactAlias(sess.DB, contactID, aliasEmail)
}

func (s *MailService) SetChatPeerCategory(peerKey, category string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return chatview.SetPeerCategoryOverride(sess.DB, peerKey, category)
}
