package omniagent

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"omnimail/internal/agentharness"
	"omnimail/internal/agentupload"
	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/outbox"
)

type Source struct {
	Kind, ID, Account, Version string
	Name, Mime                 string `json:",omitempty"`
	Sensitive                  bool
	BlobHash                   string `json:",omitempty"`
	// 新检索来源同时固定收件时间，旧版已选资料的指纹保持兼容。
	MatchTime   int64  `json:",omitempty"`
	MatchFolder string `json:",omitempty"`
}

func (rt Runtime) Begin(ctx context.Context, in Request) (*Submission, error) {
	db := rt.Session.DB
	if !config.ValidAiText(in.Prompt, 16000) || !config.ValidAiText(in.Submission, 128) || len(in.Sources) > 64 {
		return nil, ErrScope
	}
	fingerprint := digest([]any{in.Session.ID, in.Prompt, in.Skill, in.Model, in.Sources, in.IncludeChat})
	if in.Effort != "" {
		fingerprint = digest([]any{fingerprint, in.Effort})
	}
	if in.ApprovalMode != "" && in.ApprovalMode != "manual" && in.ApprovalMode != "auto" {
		return nil, ErrScope
	}
	if in.Automatic != nil && (in.ApprovalMode == "auto" || len(in.WorkspaceSnapshot) != 0) {
		return nil, ErrScope
	}
	// 旧客户端的重试仍能匹配原记录。显式选择的模式和固定视图参与本次请求去重。
	if in.ApprovalMode != "" || len(in.WorkspaceSnapshot) != 0 {
		fingerprint = digest([]any{fingerprint, in.ApprovalMode, in.WorkspaceSnapshot})
	}
	if in.Submission == "" {
		in.Submission = "local-" + rand.Text()
	}
	if previous, err := Existing(db, in.Submission, fingerprint); previous != nil || err != nil {
		return previous, err
	}
	if in.Session.ID != "" && (in.Session.Engine != "omni" || in.Session.Archived) {
		return nil, ErrBusy
	}
	s := config.LoadProfileSettings(rt.Session.ProfileDir)
	cfg, err := ai.AgentProvider(rt.Session, s)
	if err != nil {
		return nil, err
	}
	if in.Model != "" && in.Model != cfg.Model {
		return nil, ErrScope
	}
	r := &Run{Prompt: in.Prompt, Skill: in.Skill, Target: target(cfg), Session: in.Session.ID}
	if in.Automatic != nil {
		job := in.Automatic
		if job.Target != r.Target || job.Revision != s.OmniRevision || job.Session != in.Session.ID || job.Turn == "" || job.User == "" {
			return nil, ErrScope
		}
		r.ID, r.UserID, r.Background = job.Turn, job.User, true
		r.Semantic = job.Semantic
	}
	if in.Session.ID != "" && in.Automatic == nil && in.Skill == "" && isContinue(in.Prompt) {
		if resumed, err := rt.continueTurn(ctx, in, fingerprint); resumed != nil || err != nil {
			return resumed, err
		}
	}
	if err := ai.ValidateAgentEffort(rt.Session, cfg, in.Effort); err != nil {
		return nil, err
	}
	r.Progress.Effort = in.Effort
	if in.Session.ID != "" {
		if Busy(db, in.Session.ID) {
			return nil, ErrBusy
		}
		if err = rt.previousTask(ctx, &in, r, s); err != nil {
			return nil, err
		}
	}
	r.Progress.Mode = toolMode(db, r.Target)
	r.Progress.ApprovalMode = in.ApprovalMode
	if r.Progress.ApprovalMode == "" {
		r.Progress.ApprovalMode = "manual"
	}
	r.WorkspaceSnapshot = in.WorkspaceSnapshot
	r.Fingerprint = fingerprint
	r.Remember = s.OmniMemory
	r.AdvancedPermissions = s.OmniAdvancedPermissions
	r.History = in.IncludeChat && s.AiIncludeChatHistory
	r.Denied = map[string]bool{}
	for _, ref := range in.Sources {
		src, err := pinSource(ctx, rt.Session.DB, rt.Session.ProfileDir, s, ref, r.History)
		if err != nil {
			return nil, err
		}
		if src.Sensitive {
			r.Sensitive = true
			r.Private = true
		}
		r.Sources = append(r.Sources, src)
		r.Progress.Sources = append(r.Progress.Sources, agentharness.OmniSource{Ref: fmt.Sprintf("M%d", len(r.Sources)), Kind: src.Kind, ID: src.ID, AccountID: src.Account, Label: rt.title(src)})
	}
	if err := validateUploadLimits(r.Sources); err != nil {
		return nil, err
	}
	knowledge, err := rt.sessionKnowledge(ctx, s, in.Session.ID, r.Sources)
	if err != nil {
		return nil, err
	}
	r.MemoryScope = memoryScope(s, cfg, knowledge)
	r.Scope = scope(s, cfg, r)
	if r.RecallID != "" && r.Followup == nil {
		if err := rt.attachFollowup(ctx, r, s); err != nil && (isContinue(in.Prompt) || !errors.Is(err, ErrScope)) {
			return nil, err
		}
	}
	return insert(db, in.Session, in.Submission, r)
}

func pinSource(ctx context.Context, db sourceDB, profileDir string, s config.AppSettings, ref Source, history bool) (Source, error) {
	var account, version string
	var err error
	switch ref.Kind {
	case "mail":
		var mail ai.AgentMail
		mail, err = ai.InspectAgentMail(ctx, db, s, ref.ID, history)
		if err != nil {
			return ref, err
		}
		if ref.MatchFolder != "" {
			if mail.Folder != ref.MatchFolder || mail.ReceivedAt != ref.MatchTime {
				return ref, ErrScope
			}
		} else if ref.MatchTime != 0 && (mail.ReceivedAt != ref.MatchTime || mail.Folder == "drafts" || mail.Folder == "outbox") {
			return ref, ErrScope
		}
		account, version, ref.Sensitive = mail.Account, mail.Version, mail.Sensitive
	case "attachment":
		var mail string
		err = db.QueryRowContext(ctx, `SELECT m.account_id,m.id,json_array(a.filename,a.part_id,a.remote_blob_id,a.mime_type),coalesce(a.blob_sha256,'') FROM attachments a JOIN messages m ON m.id=a.message_id WHERE a.id=?`, ref.ID).Scan(&account, &mail, &version, &ref.BlobHash)
		if err == nil {
			_, err = ai.PrepareMailContext(ctx, db, s, mail, true, false)
		}
		version = digest([]string{mail, version})
	case "calendar":
		var mailID string
		err = db.QueryRowContext(ctx, `SELECT account_id,json_array(start_at,end_at,timezone,method,schedule_json,updated_at),coalesce(message_id,'') FROM calendar_events WHERE uid=? AND account_id=?`, ref.ID, ref.Account).Scan(&account, &version, &mailID)
		if err == nil && mailID != "" {
			_, err = ai.PrepareMailContext(ctx, db, s, mailID, true, false)
		}
	case "contact":
		err = db.QueryRowContext(ctx, `SELECT source_account_id,json_array(name,company,groups_json,is_vip) FROM contacts WHERE id=? AND is_blocked=0`, ref.ID).Scan(&account, &version)
		version = digest(version)
	case "draft":
		d, e := outbox.GetDraft(db, ref.ID)
		if e != nil {
			return ref, e
		}
		account, version = d.AccountID, outbox.DraftVersion(d)
	case "knowledge":
		version, err = knowledgeVersion(ctx, s.AgentKnowledgeDir, ref.ID)
	case "upload":
		var size int64
		var mime string
		err = db.QueryRowContext(ctx, `SELECT name,size,mime,sha256 FROM omni_uploads WHERE id=?`, ref.ID).Scan(&ref.Name, &size, &mime, &ref.Version)
		if err == nil {
			var actual string
			actual, err = agentupload.Version(ctx, profileDir, ref.ID, size)
			if err == nil && actual != ref.Version {
				err = ErrScope
			}
			ref.Mime = mime
		}
	default:
		return ref, errors.New("请选择邮件、草稿、日程、附件、上传文件或资料库文件")
	}
	if err != nil || ref.Account != "" && account != ref.Account {
		return ref, ErrScope
	}
	ref.Account, ref.Version = account, version
	return ref, nil
}

func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return text
}
