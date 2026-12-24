package outbox

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
)

var reSubjectPrefix = regexp.MustCompile(`^(?i:\s*(?:re|fwd|fw|回复|答复|转发)\s*[:：]\s*)+`)

func GetDraft(db interface{ QueryRow(string, ...any) *sql.Row }, draftID string) (ComposeDraftState, error) {
	cleanID := strings.TrimPrefix(strings.TrimSpace(draftID), "draftmsg-")
	var msgFolder string
	if err := db.QueryRow(`SELECT folder FROM messages WHERE id = ?`, DraftMessageID(cleanID)).Scan(&msgFolder); err == nil && msgFolder != "drafts" {
		return ComposeDraftState{}, apperr.New(apperr.CodeNotFound, "草稿已移出草稿箱")
	}
	var d ComposeDraftState
	var lockedInt int
	var toJ, ccJ, bccJ, attJ, calJ string
	err := db.QueryRow(`
		SELECT id, account_id, mode, reply_to_mail_id, locked_account,
		       to_json, cc_json, bcc_json, subject, body_text, body_html,
		       attachments_json, scheduled_at, updated_at, calendar_invite_json
		FROM drafts WHERE id = ?
	`, cleanID).Scan(
		&d.ID, &d.AccountID, &d.Mode, &d.ReplyToMailID, &lockedInt,
		&toJ, &ccJ, &bccJ, &d.Subject, &d.Body, &d.BodyHTML,
		&attJ, &d.ScheduledAtUnixMs, &d.UpdatedAtUnixMs, &calJ,
	)
	if err == sql.ErrNoRows {
		return ComposeDraftState{}, apperr.New(apperr.CodeNotFound, "草稿不存在或已发出")
	}
	if err != nil {
		return ComposeDraftState{}, err
	}
	d.LockedAccount = lockedInt != 0
	_ = json.Unmarshal([]byte(toJ), &d.To)
	_ = json.Unmarshal([]byte(ccJ), &d.Cc)
	_ = json.Unmarshal([]byte(bccJ), &d.Bcc)
	_ = json.Unmarshal([]byte(attJ), &d.Attachments)
	if calJ != "" {
		if err := json.Unmarshal([]byte(calJ), &d.CalendarInvite); err != nil {
			return ComposeDraftState{}, apperr.New(apperr.CodeInternal, "草稿的会议邀请数据无效")
		}
	}
	d.To = nonNilStrings(d.To)
	d.Cc = nonNilStrings(d.Cc)
	d.Bcc = nonNilStrings(d.Bcc)
	if d.Attachments == nil {
		d.Attachments = []DraftAttachmentDTO{}
	}
	d.ShowCcBcc = len(d.Cc) > 0 || len(d.Bcc) > 0
	d.SavedAt = time.UnixMilli(d.UpdatedAtUnixMs).Format("15:04")
	if d.ScheduledAtUnixMs > 0 {
		d.ScheduledAt = time.UnixMilli(d.ScheduledAtUnixMs).Format("2006-01-02 15:04")
	}
	return d, nil
}

func ListDrafts(db *sql.DB) ([]ComposeDraftState, error) {
	rows, err := db.Query(`
		SELECT d.id FROM drafts d
		JOIN messages m ON m.id = 'draftmsg-' || d.id
		WHERE m.folder = 'drafts'
		ORDER BY d.updated_at DESC LIMIT 200
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	out := make([]ComposeDraftState, 0, len(ids))
	for _, id := range ids {
		if d, err := GetDraft(db, id); err == nil {
			out = append(out, d)
		}
	}
	return out, nil
}

func populateReplyOrForwardDraft(db *sql.DB, settings config.AppSettings, origMailID, mode string, draft *ComposeDraftState) error {
	var accID, senderName, senderEmail, toJ, ccJ, subj, bodyText, snippet, rawHeaders string
	var sentMs int64
	err := db.QueryRow(`
		SELECT account_id, sender_name, sender_email, to_json, cc_json, subject, body_text, snippet, raw_headers, sent_at
		FROM messages WHERE id = ?
	`, origMailID).Scan(&accID, &senderName, &senderEmail, &toJ, &ccJ, &subj, &bodyText, &snippet, &rawHeaders, &sentMs)
	if err != nil {
		return apperr.New(apperr.CodeNotFound, "未找到被回复的原邮件")
	}

	draft.ReplyToMailID = origMailID
	draft.AccountID = accID
	draft.LockedAccount = settings.LockReplyToOriginalAccount

	var selfEmail, origProtocol string
	_ = db.QueryRow(`SELECT LOWER(email), protocol FROM accounts WHERE id = ?`, accID).Scan(&selfEmail, &origProtocol)
	if strings.EqualFold(strings.TrimSpace(origProtocol), "local") {
		if sendAccID, pickErr := pickInitialAccountID(db, "", settings.DefaultSendAccountID); pickErr == nil && sendAccID != "" {
			draft.AccountID = sendAccID
		}
		draft.LockedAccount = false
	}

	cleanSub := strings.TrimSpace(reSubjectPrefix.ReplaceAllString(subj, ""))
	if mode == "forward" {
		draft.Subject = "Fwd: " + cleanSub
	} else {
		draft.Subject = "Re: " + cleanSub
	}

	targets := mailproto.ResolveReplyTargets(rawHeaders, senderName, senderEmail)
	if mode == "reply" {
		if len(mailproto.ParseValidRecipients(draft.To)) == 0 {
			draft.To = mailproto.FormatReplyTargetList(targets)
		}
	} else if mode == "reply-all" {
		var origTo, origCc []mailproto.EmailAddress
		_ = json.Unmarshal([]byte(toJ), &origTo)
		_ = json.Unmarshal([]byte(ccJ), &origCc)
		draft.To, draft.Cc = replyAllRecipients(selfEmail, append(targets, origTo...), origCc)
		draft.ShowCcBcc = len(draft.Cc) > 0
	} else if mode == "forward" {
		srcText := strings.TrimSpace(bodyText)
		if srcText == "" {
			srcText = snippet
		}
		draft.Body += fmt.Sprintf(
			"\n\n--- 原始邮件 ---\n发件人：%s\n时间：%s\n主题：%s\n\n%s",
			formatAddrDisplay(senderName, senderEmail),
			time.UnixMilli(sentMs).Format("2006-01-02 15:04"),
			subj,
			srcText,
		)
		draft.Attachments = copyReadyAttachments(db, origMailID)
	}
	return nil
}

func replyAllRecipients(self string, to, cc []mailproto.EmailAddress) ([]string, []string) {
	seen := map[string]bool{strings.ToLower(strings.TrimSpace(self)): true}
	collect := func(addresses []mailproto.EmailAddress) []string {
		result := []string{}
		for _, addr := range addresses {
			key := strings.ToLower(strings.TrimSpace(addr.Email))
			formatted := mailproto.FormatRecipientDisplay(addr.Name, key)
			if formatted == "" || seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, formatted)
		}
		return result
	}
	return collect(to), collect(cc)
}

// VerifyDraftIdentityLock 校验被锁定的回复草稿是否在未显式确认解锁的情况下被切换发件账号。
func VerifyDraftIdentityLock(db *sql.DB, draftID, nextAccountID string, unlock bool) error {
	cleanID := strings.TrimPrefix(strings.TrimSpace(draftID), "draftmsg-")
	var origAccID string
	var lockedInt int
	err := db.QueryRow(`SELECT account_id, locked_account FROM drafts WHERE id = ?`, cleanID).Scan(&origAccID, &lockedInt)
	if err != nil {
		return nil
	}
	if lockedInt != 0 && !unlock && nextAccountID != "" && origAccID != "" && nextAccountID != origAccID {
		return apperr.New(apperr.CodeIdentityLocked, "回复草稿已锁定原收件邮箱，如需更换发件身份请先确认解锁")
	}
	return nil
}
