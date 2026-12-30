package omniagent

import (
	"context"
	"slices"
	"strings"

	"omnimail/internal/ai"
)

// 关联记录只保留用户问题的指针与本轮资料编号。只有前后确实讨论了同一封邮件，才沿用那段对话。
type mailContextTurn struct {
	ID   string
	Refs []string
}

func (rt Runtime) linkQuestions(ctx context.Context, r, prior *Run) {
	f := r.Followup
	if prior.ID == f.LastID || isContinue(prior.Prompt) {
		cited, _, err := rt.citedMail(ctx, prior, "")
		if err != nil {
			cited = nil
		}
		last := prior.recentFocus(cited)
		for _, pair := range f.Refs {
			old, current, ok := strings.Cut(pair, refSeparator)
			if ok && last[old] {
				f.LastFocus = append(f.LastFocus, current)
			}
		}
	}
	f.Related = rt.relatedMailTurns(ctx, r, prior)
}

func (f *mailFollowup) sameTopic(refs []string) bool {
	return slices.ContainsFunc(refs, func(ref string) bool { return slices.Contains(f.Focus, ref) })
}

func (rt Runtime) relatedMailTurns(ctx context.Context, r, prior *Run) []mailContextTurn {
	f := r.Followup
	if f.Legacy || len(f.Focus) == 0 {
		return nil
	}
	active := make(map[string]string)
	for _, ref := range f.Focus {
		if mail, ok := r.mailByRef(ref); ok {
			active[mail.ID] = ref
		}
	}
	var turns []mailContextTurn
	seen := map[string]bool{prior.ID: true}
	for prior.Followup != nil && len(seen) < recentMailTasks && ctx.Err() == nil {
		id := prior.Followup.LastID
		if id == "" || seen[id] {
			break
		}
		seen[id] = true
		previous, err := rt.priorContext(r, id)
		if err == nil {
			_, _, err = rt.currentScope(previous)
		}
		if err != nil {
			break
		}
		cited, _, err := rt.citedMail(ctx, previous, "")
		if err != nil {
			break
		}
		focus := previous.recentFocus(cited)
		shared := map[string]string{}
		var refs []string
		for _, item := range previous.Progress.Sources {
			ref, ok := active[item.ID]
			if !ok || !focus[item.Ref] {
				continue
			}
			mail, ok := r.mailByRef(ref)
			old, found := previous.mailByRef(item.Ref)
			if !ok || !found || old.ID != mail.ID || old.Account != mail.Account || old.Version != mail.Version {
				continue
			}
			shared[item.ID] = ref
			refs = append(refs, ref)
		}
		if len(refs) == 0 {
			break
		}
		if id != f.LastID && !isContinue(previous.Prompt) {
			turns = append(turns, mailContextTurn{ID: id, Refs: refs})
		}
		prior, active = previous, shared
	}
	return turns
}

func (rt Runtime) question(ctx context.Context, r *Run, id string) (string, error) {
	var prompt string
	err := rt.Session.DB.QueryRowContext(ctx, `SELECT q.content FROM omni_runs p JOIN agent_turns q ON q.id=p.user_id
 WHERE p.id=? AND p.session_id=? AND p.target=? AND p.scope NOT LIKE 'cleared-%' AND q.skill_id=''`, id, r.Session, r.Target).Scan(&prompt)
	if err != nil {
		return "", ErrScope
	}
	return ai.RedactOutgoingPrompt(prompt), nil
}

func (rt Runtime) relatedQuestions(ctx context.Context, r *Run) []map[string]any {
	var history []map[string]any
	remaining := 2000
	for _, turn := range r.Followup.Related {
		if !r.Followup.sameTopic(turn.Refs) {
			break
		}
		prompt, err := rt.question(ctx, r, turn.ID)
		if err != nil || remaining <= 0 {
			break
		}
		line := clip(prompt, remaining)
		refs := turn.Refs
		if r.Followup.aboutOne() {
			refs = r.Followup.Focus
		}
		history = append(history, map[string]any{"用户要求": line, "对应本次编号": refs})
		remaining -= len([]rune(line))
	}
	return history
}

func (f *mailFollowup) aboutOne() bool {
	return f != nil && f.Single != nil && *f.Single
}

func (r *Run) confirmedRef(ref string) bool {
	f := r.Followup
	return f.aboutOne() && len(f.Focus) == 1 && f.Focus[0] == ref
}

func (f *mailFollowup) visibleMapping() []string {
	if !f.aboutOne() {
		return f.Refs
	}
	var relevant []string
	for _, pair := range f.Refs {
		_, ref, ok := strings.Cut(pair, refSeparator)
		if ok && slices.Contains(f.Focus, ref) {
			relevant = append(relevant, pair)
		}
	}
	return relevant
}

func (f *mailFollowup) currentRef(old string) string {
	for _, pair := range f.Refs {
		before, after, ok := strings.Cut(pair, refSeparator)
		if ok && before == old {
			return after
		}
	}
	return ""
}
