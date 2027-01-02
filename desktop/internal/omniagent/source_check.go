package omniagent

import (
	"context"
	"database/sql"
	"fmt"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

// 会话执行和入队事务复用同一套版本核对。在事务中只从该事务读取本机记录。
type sourceDB interface {
	ai.MailReader
	QueryRow(string, ...any) *sql.Row
}

func (rt Runtime) settings(ctx context.Context, r *Run) (config.AppSettings, ai.ProviderConfig, error) {
	return rt.checkSources(ctx, rt.Session.DB, r, "")
}

// 对话只固定模型 ID，恢复时仍按当前工作空间复查渠道、凭据及共享范围。
func (rt Runtime) runSettings(r *Run) config.AppSettings {
	s := config.LoadProfileSettings(rt.Session.ProfileDir)
	if r.ChatModel != "" {
		s.AiModel = r.ChatModel
	}
	return r.Binding.apply(s)
}

func (rt Runtime) currentScope(r *Run) (config.AppSettings, ai.ProviderConfig, error) {
	s := rt.runSettings(r)
	cfg, err := ai.AgentProvider(rt.Session, s)
	if err != nil || r.Scope != scope(s, cfg, r) || rt.Session.Ctx.Err() != nil || len(r.Progress.Sources) < len(r.Sources) {
		return s, cfg, ErrScope
	}
	return s, cfg, nil
}

func (rt Runtime) checkSources(ctx context.Context, db sourceDB, r *Run, updatedDraft string) (config.AppSettings, ai.ProviderConfig, error) {
	s, cfg, err := rt.currentScope(r)
	if err != nil {
		return s, cfg, err
	}
	for i, ref := range r.Sources {
		selected := r.Progress.Sources[i]
		if selected.ID != ref.ID || selected.AccountID != ref.Account || selected.Kind != ref.Kind || selected.Ref != fmt.Sprintf("M%d", i+1) {
			return s, cfg, ErrScope
		}
		if ref.Kind == "draft" && updatedDraft != "" && ref.ID == updatedDraft {
			continue
		}
		// 远程附件只接受本次授权读取的指纹。修改局部副本，保留首次选择时的范围。
		if ref.Kind == "attachment" && ref.BlobHash == "" {
			ref.BlobHash = r.Materials[selected.Ref]
		}
		r.applyMatch(&ref, selected.Ref)
		current, e := pinSource(ctx, db, rt.Session.ProfileDir, s, ref, r.History)
		if e != nil || current != ref {
			return s, cfg, ErrScope
		}
	}
	for _, ref := range r.Extra {
		current, e := pinSource(ctx, db, rt.Session.ProfileDir, s, ref, false)
		if e != nil || current != ref {
			return s, cfg, ErrScope
		}
	}
	for _, file := range r.WorkspaceFiles {
		if err := rt.checkWorkspaceFile(ctx, db, s, file); err != nil {
			return s, cfg, err
		}
	}
	return s, cfg, checkCalendars(ctx, db, r)
}

func (rt Runtime) checkBeforeSend(ctx context.Context, tx *sql.Tx, r *Run) error {
	var current bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM omni_runs WHERE id=? AND status='running' AND seq=?)`, r.ID, r.Seq).Scan(&current)
	if err != nil || !current {
		return ErrStale
	}
	_, _, err = rt.checkSources(ctx, tx, r, "")
	return err
}

func (r *Run) applyMatch(src *Source, ref string) {
	if at, matched := r.MatchedAt[ref]; matched {
		src.MatchFolder = r.MatchedFolders[ref]
		src.MatchTime = at
	}
}
