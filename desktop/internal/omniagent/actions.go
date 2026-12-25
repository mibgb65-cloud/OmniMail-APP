package omniagent

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/outbox"
)

func ActionID(turn, ref string) string { return turn + "/" + ref }

// M 编号指向已选资料，S 编号指向这次任务的补充来源。两者都按原信或原草稿核对。
func (r *Run) replySource(reply agentharness.OmniReply) (Source, bool) {
	src, ok := r.sourceByRef(reply.Ref)
	if !ok || !r.readRef(reply.Ref) {
		return Source{}, false
	}
	if src.Kind == "mail" {
		return src, src.ID == reply.MailID && reply.DraftID == ""
	}
	return src, src.Kind == "draft" && src.ID == reply.DraftID && reply.MailID == ""
}

func (rt Runtime) SaveReply(ctx context.Context, turn, ref, body string) (string, error) {
	r, err := Load(rt.Session.DB, turn)
	if err != nil || r.Status != "completed" || !config.ValidAiText(body, 8000) || strings.TrimSpace(body) == "" {
		return "", ErrStale
	}
	action := ActionID(turn, ref)
	var existing string
	if rt.Session.DB.QueryRow(`SELECT draft_id FROM omni_actions WHERE id=?`, action).Scan(&existing) == nil {
		return existing, nil
	}
	if r.Private || r.Progress.Partial {
		r.Scope = r.FingerprintScope
	}
	if _, _, err = rt.settings(ctx, r); err != nil {
		return "", err
	}
	for _, preview := range r.Progress.Replies {
		if preview.Ref != ref {
			continue
		}
		src, ok := r.replySource(preview)
		if !ok {
			return "", ErrScope
		}
		saved, err := outbox.SaveOmniReply(rt.Session, r.ID, action, preview.MailID, preview.DraftID, src.Version, body)
		return saved.ID, err
	}
	return "", ErrScope
}

// 追加后原草稿版本发生了预期变更，该草稿改用操作记录中的新版本核验。
func (rt Runtime) CheckSend(ctx context.Context, turn, ref string) error {
	return rt.CheckSendSources(ctx, rt.Session.DB, turn, ref)
}

func (rt Runtime) CheckSendSources(ctx context.Context, db sourceDB, turn, ref string) error {
	r, err := Load(db, turn)
	if err != nil || r.Status != "completed" {
		return ErrStale
	}
	var draft string
	if err = db.QueryRowContext(ctx, `SELECT draft_id FROM omni_actions WHERE id=? AND run_id=?`, ActionID(turn, ref), turn).Scan(&draft); err != nil {
		return ErrStale
	}
	if r.Private || r.Progress.Partial {
		r.Scope = r.FingerprintScope
	}
	for _, reply := range r.Progress.Replies {
		if reply.Ref != ref {
			continue
		}
		if _, ok := r.replySource(reply); !ok || reply.DraftID != "" && reply.DraftID != draft {
			return ErrScope
		}
		_, _, err = rt.checkSources(ctx, db, r, reply.DraftID)
		return err
	}
	return ErrScope
}

func ReplyStatus(db *sql.DB, turn, ref string) (agentharness.OmniReply, error) {
	item := agentharness.OmniReply{Ref: ref}
	err := db.QueryRow(`SELECT a.draft_id,coalesce(a.approval_id,''),coalesce(j.state,
  CASE WHEN p.state='pending_approval' AND p.expires_at<=unixepoch('subsec')*1000 THEN 'expired' ELSE p.state END,'saved')
  FROM omni_actions a LEFT JOIN mcp_send_approvals p ON a.approval_id=p.id LEFT JOIN outbox_jobs j ON j.id=a.job_id WHERE a.id=? AND a.run_id=?`, ActionID(turn, ref), turn).Scan(&item.DraftID, &item.ApprovalID, &item.State)
	if errors.Is(err, sql.ErrNoRows) {
		return item, nil
	}
	if err == nil && item.DraftID != "" {
		var body string
		if db.QueryRow(`SELECT body_text FROM drafts WHERE id=?`, item.DraftID).Scan(&body) == nil {
			item.Body = body
		}
	}
	return item, err
}
