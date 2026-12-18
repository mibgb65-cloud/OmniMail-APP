package services

import (
	"context"

	"omnimail/internal/ai"
)

func (s *AiService) ExtractCalendarSuggestion(ctx context.Context, mailID, timezone string, consentConfirmed bool) (*ai.CalendarSuggestion, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return s.gateway.ExtractCalendarSuggestion(ctx, sess, mailID, timezone, consentConfirmed)
}

func (s *AiService) GetCachedCalendarSuggestion(ctx context.Context, mailID, timezone string) (*ai.CalendarSuggestion, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return s.gateway.GetCachedCalendarSuggestion(ctx, sess, mailID, timezone)
}
