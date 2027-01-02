package outbox

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func DraftMessageID(draftID string) string {
	return "draftmsg-" + strings.TrimPrefix(draftID, "draftmsg-")
}

// CreateDraft 初始化新建/回复/全部回复/转发草稿，自动应用发件身份锁定与签名注入。
func CreateDraft(db *sql.DB, settings config.AppSettings, req CreateDraftRequest) (ComposeDraftState, error) {
	if req.Mode == "draft-copy" {
		return copyMailboxDraft(db, req.ReplyToMailID)
	}
	return CreateClientDraft(db, settings, req, false)
}

func CreateClientDraft(db *sql.DB, settings config.AppSettings, req CreateDraftRequest, background bool) (ComposeDraftState, error) {
	draft, err := PrepareDraft(db, settings, req)
	if err != nil {
		return ComposeDraftState{}, err
	}
	return SaveClientDraft(db, draft, background)
}

// PrepareDraft 在内存中准备草稿，供调用方核验实际发件账号、补齐收件人与正文后一次保存。
func PrepareDraft(db *sql.DB, settings config.AppSettings, req CreateDraftRequest) (ComposeDraftState, error) {
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "new"
	}
	rnd := make([]byte, 5)
	_, _ = rand.Read(rnd)
	now := time.Now()
	cc := nonNilStrings(req.PrefillCc)
	bcc := nonNilStrings(req.PrefillBcc)
	draft := ComposeDraftState{
		ID:          fmt.Sprintf("draft-%d-%s", now.UnixMilli(), hex.EncodeToString(rnd)),
		Mode:        mode,
		Minimized:   false,
		To:          nonNilStrings(req.PrefillTo),
		Cc:          cc,
		Bcc:         bcc,
		ShowCcBcc:   len(cc) > 0 || len(bcc) > 0,
		Subject:     req.Subject,
		Body:        req.Body,
		Attachments: []DraftAttachmentDTO{},
		SavedAt:     now.Format("15:04"),
	}

	if mode == "reply" || mode == "reply-all" || mode == "forward" {
		if err := populateReplyOrForwardDraft(db, settings, req.ReplyToMailID, mode, &draft); err != nil {
			return ComposeDraftState{}, err
		}
	} else {
		accID, err := pickInitialAccountID(db, req.AccountID, settings.DefaultSendAccountID)
		if err != nil {
			return ComposeDraftState{}, err
		}
		draft.AccountID = accID
		draft.LockedAccount = false
	}

	if settings.AutoAppendSignature {
		appendAccountSignatureToDraft(db, &draft)
	}
	return draft, nil
}

func SaveClientDraft(db *sql.DB, draft ComposeDraftState, background bool) (ComposeDraftState, error) {
	if background {
		return saveWithUpdate(db, draft, markAutomationDraft)
	}
	return SaveDraft(db, draft)
}

// SaveDraft 原子写入草稿并同步更新草稿箱列表镜像记录；若身份已锁定且未经确认切号则拒绝。
func SaveDraft(db *sql.DB, draft ComposeDraftState) (ComposeDraftState, error) {
	return saveWithUpdate(db, draft, nil)
}

func saveWithUpdate(db *sql.DB, draft ComposeDraftState, update func(*sql.Tx, ComposeDraftState) error) (ComposeDraftState, error) {
	calendarJSON := ""
	if draft.CalendarInvite != nil {
		if err := draft.CalendarInvite.Validate(); err != nil {
			return ComposeDraftState{}, apperr.New(apperr.CodeInvalidInput, err.Error())
		}
		data, err := json.Marshal(draft.CalendarInvite)
		if err != nil {
			return ComposeDraftState{}, err
		}
		calendarJSON = string(data)
	}
	draft.ID = strings.TrimPrefix(strings.TrimSpace(draft.ID), "draftmsg-")
	if draft.ID == "" {
		rnd := make([]byte, 5)
		_, _ = rand.Read(rnd)
		draft.ID = fmt.Sprintf("draft-%d-%s", time.Now().UnixMilli(), hex.EncodeToString(rnd))
	}
	if err := VerifyDraftIdentityLock(db, draft.ID, draft.AccountID, draft.UnlockIdentity); err != nil {
		return ComposeDraftState{}, err
	}
	if draft.UnlockIdentity {
		draft.LockedAccount = false
	}
	if draft.Mode == "" {
		draft.Mode = "new"
	}
	draft.To = nonNilStrings(draft.To)
	draft.Cc = nonNilStrings(draft.Cc)
	draft.Bcc = nonNilStrings(draft.Bcc)
	if draft.Attachments == nil {
		draft.Attachments = []DraftAttachmentDTO{}
	}

	now := time.Now()
	nowMs := now.UnixMilli()
	draft.SavedAt = now.Format("15:04")
	draft.UpdatedAtUnixMs = nowMs

	toJ, _ := json.Marshal(draft.To)
	ccJ, _ := json.Marshal(draft.Cc)
	bccJ, _ := json.Marshal(draft.Bcc)
	attJ, _ := json.Marshal(draft.Attachments)
	lockInt := 0
	if draft.LockedAccount {
		lockInt = 1
	}

	tx, err := db.Begin()
	if err != nil {
		return ComposeDraftState{}, err
	}
	defer tx.Rollback()
	if update != nil {
		if err = update(tx, draft); err != nil {
			return ComposeDraftState{}, err
		}
	} else if err = checkDraftRestoration(tx, draft.ID); err != nil {
		return ComposeDraftState{}, err
	}
	_, err = tx.Exec(`
		INSERT INTO drafts (
			id, account_id, mode, reply_to_mail_id, locked_account,
			to_json, cc_json, bcc_json, subject, body_text, body_html,
			attachments_json, scheduled_at, updated_at, calendar_invite_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			account_id=excluded.account_id,
			mode=excluded.mode,
			reply_to_mail_id=excluded.reply_to_mail_id,
			locked_account=excluded.locked_account,
			to_json=excluded.to_json,
			cc_json=excluded.cc_json,
			bcc_json=excluded.bcc_json,
			subject=excluded.subject,
			body_text=excluded.body_text,
			body_html=excluded.body_html,
			attachments_json=excluded.attachments_json,
			calendar_invite_json=excluded.calendar_invite_json,
			scheduled_at=excluded.scheduled_at,
			updated_at=excluded.updated_at
	`,
		draft.ID, draft.AccountID, draft.Mode, draft.ReplyToMailID, lockInt,
		string(toJ), string(ccJ), string(bccJ), draft.Subject, draft.Body, draft.BodyHTML,
		string(attJ), draft.ScheduledAtUnixMs, nowMs, calendarJSON,
	)
	if err != nil {
		return ComposeDraftState{}, err
	}
	if _, err = tx.Exec(`UPDATE mcp_send_approvals SET state='rejected',resolved_at=? WHERE state='pending_approval' AND draft_id=? AND NOT EXISTS
 (SELECT 1 FROM omni_actions WHERE approval_id=mcp_send_approvals.id AND version=?3) AND NOT EXISTS
 (SELECT 1 FROM mcp_approval_versions WHERE approval_id=mcp_send_approvals.id AND version=?3)`, nowMs, draft.ID, DraftVersion(draft)); err != nil {
		return ComposeDraftState{}, err
	}
	if err = upsertDraftPreviewMessage(tx, draft, nowMs); err != nil {
		return ComposeDraftState{}, err
	}
	if err = tx.Commit(); err != nil {
		return ComposeDraftState{}, err
	}
	return draft, nil
}
