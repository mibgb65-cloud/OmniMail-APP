package omniagent

import (
	"context"
	"encoding/json"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/config"
)

// 仅在授权关联后，从同会话最近答复中提取邮件编号。原信正文仍按本次授权重新读取。
const recentMailTasks = 12

type mailCitation struct {
	runID, mailID, ref string
	matched            map[string]bool
}

func (rt Runtime) citedMail(ctx context.Context, prior *Run, prompt string) (map[string]bool, mailCitation, error) {
	limit := 1
	if prompt != "" {
		limit = recentMailTasks
	}
	rows, err := rt.Session.DB.QueryContext(ctx, `SELECT p.id,a.content,coalesce(json_extract(p.checkpoint,'$.Progress.sources'),'[]')
 FROM omni_runs p JOIN agent_turns a ON a.id=p.id JOIN agent_turns q ON q.id=p.user_id
 WHERE p.session_id=? AND p.target=? AND p.rowid<=(SELECT rowid FROM omni_runs WHERE id=?)
 AND p.status='completed' AND p.scope NOT LIKE 'cleared-%' AND q.skill_id=''
 AND coalesce(json_extract(p.checkpoint,'$.Background'),0)=0
 AND coalesce(json_extract(p.checkpoint,'$.Sensitive'),0)=0
 AND coalesce(json_extract(p.checkpoint,'$.Excluded'),0)=0
 AND coalesce(json_extract(p.checkpoint,'$.Progress.partial'),0)=0 ORDER BY p.rowid DESC LIMIT ?`, prior.Session, prior.Target, prior.ID, limit)
	if err != nil {
		return nil, mailCitation{}, err
	}
	defer rows.Close()
	focus := map[string]bool{}
	match := mailCitation{matched: map[string]bool{}}
	for rows.Next() {
		var id, answer, raw string
		if err := rows.Scan(&id, &answer, &raw); err != nil {
			return nil, mailCitation{}, err
		}
		if match.runID != "" {
			continue
		}
		refs := mailMentions(answer)
		var sources []agentharness.OmniSource
		if err := json.Unmarshal([]byte(raw), &sources); err != nil {
			return nil, mailCitation{}, ErrScope
		}
		for _, item := range sources {
			if item.Kind != "mail" || !refs[item.Ref] {
				continue
			}
			if id == prior.ID {
				focus[item.Ref] = true
			}
			if prompt == "" || !mentionsSubject(prompt, item.Label) {
				continue
			}
			match.matched[item.ID] = true
			if match.mailID == "" {
				match.runID, match.mailID, match.ref = id, item.ID, item.Ref
			}
		}
	}
	return focus, match, rows.Err()
}

// 兼容旧记录中“继续”逐轮指向上一次“继续”的情况。新记录直接指向最近的具体问题。
func (rt Runtime) lastQuestion(prior *Run) (string, string, error) {
	for range recentMailTasks {
		if !isContinue(prior.Prompt) || prior.Followup == nil {
			return prior.ID, prior.Prompt, nil
		}
		previous, err := Load(rt.Session.DB, prior.Followup.LastID)
		if err != nil || previous.Session != prior.Session || previous.Target != prior.Target || strings.HasPrefix(previous.Scope, "cleared-") ||
			previous.Sensitive || previous.Excluded {
			return "", "", ErrScope
		}
		prior = previous
	}
	return prior.ID, prior.Prompt, nil
}

func (rt Runtime) priorContext(r *Run, id string) (*Run, error) {
	prior, err := Load(rt.Session.DB, id)
	if err != nil || prior.Session != r.Session || prior.Target != r.Target || prior.Background || prior.Skill != "" ||
		strings.HasPrefix(prior.Scope, "cleared-") || prior.Sensitive || prior.Excluded ||
		prior.Progress.Partial && !isContinue(r.Prompt) || !prior.hasMailContext() {
		return nil, ErrScope
	}
	if prior.Status != "completed" && !(prior.Status == "failed" && isContinue(r.Prompt) && id == r.RecallID) {
		return nil, ErrScope
	}
	if prior.Private || prior.Progress.Partial {
		prior.Scope = prior.FingerprintScope
	}
	return prior, nil
}

func (rt Runtime) priorMail(ctx context.Context, r *Run, id string) (*Run, error) {
	prior, err := rt.priorContext(r, id)
	if err != nil {
		return nil, err
	}
	s := config.LoadProfileSettings(rt.Session.ProfileDir)
	cfg, err := ai.AgentProvider(rt.Session, s)
	if err != nil {
		return nil, err
	}
	if prior.MemoryScope != "" {
		if prior.MemoryScope != r.memoryKey() {
			return nil, ErrScope
		}
	} else if scope(s, cfg, prior) != prior.Scope {
		return nil, ErrScope
	}
	prior.Scope = scope(s, cfg, prior)
	if _, _, err := rt.checkSources(ctx, rt.Session.DB, prior, ""); err != nil {
		return nil, err
	}
	return prior, nil
}

func (rt Runtime) focusMail(ctx context.Context, r, prior *Run, s config.AppSettings, f *mailFollowup) (*Run, map[string]bool, error) {
	lastID, question, err := rt.lastQuestion(prior)
	if err != nil {
		return nil, nil, err
	}
	f.LastID = lastID
	if f.Legacy || len(r.Sources) > 0 && !r.AutoMail {
		return prior, nil, nil
	}
	// 用户本轮直接指定的编号属于紧邻任务，不能回退到同名主题或其他历史候选。
	if refs, explicit := explicitMailRefs(r, prior, r.Prompt); explicit && len(refs) == 0 {
		return prior, nil, nil
	} else if len(refs) > 0 {
		for ref := range refs {
			if _, ok := prior.mailByRef(ref); !ok {
				f.Single = new(true)
				return prior, nil, nil
			}
		}
		single := len(refs) == 1
		f.Single = &single
		return prior, refs, nil
	}
	prompt := r.Prompt
	if isContinue(prompt) {
		prompt = question
	}
	groupPrompt := prompt
	if !s.AiIncludeSenderAndAttachments {
		prompt = ""
	}
	focus, match, err := rt.citedMail(ctx, prior, prompt)
	if err != nil {
		return nil, nil, err
	}
	if match.runID != "" {
		if match.runID != prior.ID {
			prior, err = rt.priorMail(ctx, r, match.runID)
			if err != nil {
				return nil, nil, err
			}
			if !isContinue(r.Prompt) {
				f.LastID = prior.ID
			}
		}
		if len(match.matched) > 1 {
			if candidates := prior.subjectCandidates(match.matched); len(candidates) > 0 {
				f.Single = new(true)
				return prior, candidates, nil
			}
		}
		f.Single = new(true)
		focus = map[string]bool{match.ref: true}
	} else {
		if refs := prior.partialSubjectRefs(focus, prompt); len(refs) > 0 {
			if len(refs) == 1 {
				f.Single = new(true)
			}
			return prior, refs, nil
		}
		focus = prior.recentFocusFor(focus, groupPrompt)
		if len(focus) == 1 && (prior.Followup.aboutOne() || prior.OpenedRef != "") && !asksTopicGroup(groupPrompt) {
			f.Single = new(true)
		}
	}
	return prior, focus, nil
}
