package omniagent

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"omnimail/internal/agentharness"
)

func isContinue(prompt string) bool {
	switch strings.ToLower(strings.TrimRight(strings.TrimSpace(prompt), "。.!！")) {
	case "继续", "请继续", "continue", "resume":
		return true
	}
	return false
}

// 文字续接复用原问答。决定与提交指纹在同一事务写入，重试只能取回原消息。
func (rt Runtime) continueTurn(ctx context.Context, in Request, fingerprint string) (*Submission, error) {
	db := rt.Session.DB
	prefix := "decision.resume." + digest(in.Submission) + "."
	var id, prior string
	err := db.QueryRowContext(ctx, `SELECT s.run_id,s.call_id FROM omni_runs r JOIN omni_steps s ON s.run_id=r.id
 WHERE r.session_id=? AND s.tool='resume' AND s.call_id GLOB ?`, in.Session.ID, prefix+"*").Scan(&id, &prior)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		err = db.QueryRowContext(ctx, `SELECT id FROM omni_runs WHERE session_id=? AND status='interrupted'`, in.Session.ID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
	case err == nil && prior != prefix+fingerprint:
		return nil, ErrStale
	}
	if err != nil {
		return nil, err
	}
	r, err := Load(db, id)
	if err != nil || r.Background {
		return nil, ErrStale
	}
	user, assistant, err := agentharness.GetTurnPair(db, r.Session, r.UserID, r.ID)
	if err != nil {
		return nil, err
	}
	if prior == "" {
		if _, err = rt.resolve(ctx, r, "resume", "", prefix+fingerprint); err != nil {
			return nil, err
		}
		assistant.Status, assistant.Content = r.Status, ""
		assistant.Progress.Omni.Seq = r.Seq
		assistant.Progress.Omni.PausedBy = ""
		assistant.Progress.Omni.StartedAt = r.Progress.StartedAt
		assistant.Progress.Omni.ActiveTool = r.Progress.ActiveTool
	}
	return &Submission{Session: in.Session, User: user, Assistant: assistant, Run: r, New: prior == ""}, nil
}
