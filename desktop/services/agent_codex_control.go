package services

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

type turnControl struct {
	catalog              func(context.Context) ([]agentharness.McpServerInfo, error)
	done                 chan struct{}
	wait                 *codexQuestionWait
	profileID, sessionID string
	preview              omniPreview
	steer                func(context.Context, string) error
}

func (k *serviceTurnSink) OnTextSnapshot(text string) {
	k.emitActivity(&text, nil)
}

func (k *serviceTurnSink) emitActivity(snapshot *string, progress *agentharness.CodexProgress) {
	if k.svc.bus == nil {
		return
	}
	k.svc.bus.Emit(events.AgentTurnDelta, events.AgentTurnDeltaPayload{
		ProfileID: k.profileID, SessionID: k.sessionID, TurnID: k.turnID, Engine: k.engine,
		Status: "running", ContentSnapshot: snapshot, Progress: progress,
	})
}

func (s *AgentService) SteerTurn(ctx context.Context, turnID, text string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	s.mu.Lock()
	control := s.controls[turnID]
	s.mu.Unlock()
	if control.profileID != sess.Meta.ID || control.wait != nil || control.steer == nil {
		return apperr.New(apperr.CodeInvalidInput, "当前回复尚未就绪或已结束")
	}
	return control.steer(ctx, strings.TrimSpace(text))
}

func (s *AgentService) RenameSession(id, title string) (agentharness.AgentSessionDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return agentharness.AgentSessionDTO{}, err
	}
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 100 || !utf8.ValidString(title) {
		return agentharness.AgentSessionDTO{}, apperr.New(apperr.CodeInvalidInput, "会话标题应为 1 至 100 个字符")
	}
	if _, err = sess.DB.ExecContext(sess.Ctx, `UPDATE agent_sessions SET title=?,updated_at=? WHERE id=?`, title, time.Now().UnixMilli(), id); err != nil {
		return agentharness.AgentSessionDTO{}, err
	}
	return agentharness.GetSession(sess.DB, id)
}
