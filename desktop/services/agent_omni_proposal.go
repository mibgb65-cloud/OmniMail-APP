package services

import (
	"context"

	"omnimail/internal/agentharness"
	"omnimail/internal/events"
	"omnimail/internal/omniagent"
)

func (s *AgentService) OmniProposalAction(ctx context.Context, profile, turn, ref string, confirm bool) (agentharness.OmniProposal, error) {
	var empty agentharness.OmniProposal
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return empty, err
	}
	if sess.Meta.ID != profile || len(turn) > 128 || len(ref) > 16 {
		return empty, omniagent.ErrScope
	}
	if !confirm {
		return omniagent.ProposalStatus(sess.DB, turn, ref)
	}
	s.submitMu.Lock()
	defer s.submitMu.Unlock()
	item, err := s.omni(sess).ApplyProposal(ctx, turn, ref)
	if err == nil && s.bus != nil && sess.Ctx.Err() == nil {
		if item.Kind == "calendar_preview" {
			s.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{ProfileID: profile})
		} else {
			s.bus.Emit(events.AgentAutomation, map[string]string{"profileId": profile, "status": "proposed"})
		}
	}
	return item, err
}
