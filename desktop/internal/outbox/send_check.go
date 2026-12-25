package outbox

import (
	"database/sql"

	"omnimail/internal/automation"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

type CheckedDraft struct {
	Saved ComposeDraftState    `json:"saved"`
	Check automation.SendCheck `json:"check"`
}

// 后台保存可能与提交同时发生。发送确认只对应用户刚才提交的那一版草稿。
func SaveAndCheck(sess *profilemgr.Session, profileID string, draft ComposeDraftState) (CheckedDraft, error) {
	if profileID == "" || profileID != sess.Meta.ID || sess.Ctx.Err() != nil {
		return CheckedDraft{}, errApprovalChanged
	}
	saved, err := SaveDraft(sess.DB, draft)
	if err != nil {
		return CheckedDraft{}, err
	}
	check, err := checkDraftVersion(sess, saved.ID, DraftVersion(saved))
	return CheckedDraft{Saved: saved, Check: check}, err
}

func checkDraftVersion(sess *profilemgr.Session, id, expected string) (automation.SendCheck, error) {
	tx, err := sess.DB.BeginTx(sess.Ctx, nil)
	if err != nil {
		return automation.SendCheck{}, err
	}
	defer tx.Rollback()
	d, err := GetDraft(tx, id)
	if err != nil {
		return automation.SendCheck{}, err
	}
	version := DraftVersion(d)
	if version != expected {
		return automation.SendCheck{}, errApprovalChanged
	}
	return automation.CheckSend(tx, d.AccountID, d.ID, version, nil)
}

// 最终检查和投递队列共用事务。自动回复、日程应答、MCP 与写信窗口经过同一入口。
func checkOutgoing(tx *sql.Tx, account, mail string, built *mailproto.BuiltMessage, in mailproto.BuildMessageInput, d *ComposeDraftState, token string) error {
	id, version := "", ""
	if d != nil {
		saved, err := GetDraft(tx, d.ID)
		if err != nil {
			return err
		}
		id, version = d.ID, DraftVersion(*d)
		if err = checkDraftAvailable(tx, id); err != nil {
			return err
		}
		if version != DraftVersion(saved) {
			return errApprovalChanged
		}
	}
	p := &mailproto.ParsedEmail{Subject: in.Subject, BodyText: in.BodyText, BodyHTML: in.BodyHTML, To: built.ToAddrs, Cc: built.CcAddrs, Bcc: built.BccAddrs, InReplyTo: in.InReplyTo, RawICS: in.CalendarICS}
	p.Sender = mailproto.EmailAddress{Name: in.FromName, Email: built.FromEnvelope}
	for _, a := range built.Files {
		p.Attachments = append(p.Attachments, mailproto.ParsedAttachment{Filename: a.Filename, Ext: a.Ext, RemoteSize: a.RemoteSize})
	}
	check, err := automation.CheckSend(tx, account, id, version, p)
	if err != nil {
		return err
	}
	return check.Enforce(tx, token, mail)
}

func markAutomationDraft(tx *sql.Tx, d ComposeDraftState) error {
	_, err := tx.Exec(`INSERT INTO automation_drafts(draft_id) VALUES (?)`, d.ID)
	return err
}
