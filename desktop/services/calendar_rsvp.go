package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

type CalendarResponder struct {
	sched *outbox.Scheduler
}

func NewCalendarResponder(sched *outbox.Scheduler) *CalendarResponder {
	return &CalendarResponder{sched: sched}
}

func (c *CalendarResponder) RespondInvite(ctx context.Context, sess *profilemgr.Session, mailID, rsvp string) (search.MeetingInviteDTO, error) {
	mailID = strings.TrimSpace(mailID)
	status := strings.ToLower(strings.TrimSpace(rsvp))
	if status != "accepted" && status != "tentative" && status != "declined" {
		return search.MeetingInviteDTO{}, apperr.New(apperr.CodeInvalidInput, "日程回复状态无效")
	}

	var accID, rfcID, meetJSON string
	err := sess.DB.QueryRowContext(ctx, `
		SELECT account_id, rfc_message_id, meeting_invite_json
		FROM messages WHERE id = ?
	`, mailID).Scan(&accID, &rfcID, &meetJSON)
	if err != nil {
		return search.MeetingInviteDTO{}, apperr.New(apperr.CodeNotFound, "未找到该会议邀请邮件")
	}

	var selfEmail, selfName string
	if err := sess.DB.QueryRowContext(ctx, `SELECT LOWER(email), COALESCE(NULLIF(sender_name,''), name) FROM accounts WHERE id=?`, accID).
		Scan(&selfEmail, &selfName); err != nil {
		return search.MeetingInviteDTO{}, err
	}
	var inv mailproto.ParsedMeetingInvite
	if json.Unmarshal([]byte(meetJSON), &inv) != nil || inv.UID == "" || inv.Method != "REQUEST" ||
		inv.OrganizerEmail == "" || strings.EqualFold(inv.OrganizerEmail, selfEmail) {
		return search.MeetingInviteDTO{}, apperr.New(apperr.CodeInvalidInput, "该日程不支持回复")
	}
	found := false
	for i := range inv.Attendees {
		if strings.EqualFold(inv.Attendees[i].Email, selfEmail) {
			inv.Attendees[i].Status = status
			found = true
		}
	}
	if !found {
		return search.MeetingInviteDTO{}, apperr.New(apperr.CodeInvalidInput, "当前邮箱不在邀请的参会人列表中")
	}
	inv.RSVP = status
	updatedJSON, err := json.Marshal(inv)
	if err != nil {
		return search.MeetingInviteDTO{}, err
	}
	if c.sched == nil {
		return search.MeetingInviteDTO{}, apperr.New(apperr.CodeInternal, "发件服务尚未就绪，请稍后重试")
	}
	if icsReply := mailproto.BuildICSReplyPayload(inv, selfName, selfEmail, status); icsReply != "" {
		subjectLabel := map[string]string{"accepted": "已接受", "tentative": "暂定", "declined": "已婉拒"}
		bodyAction := map[string]string{"accepted": "接受了", "tentative": "暂定参加", "declined": "婉拒了"}
		name := strings.TrimSpace(selfName)
		sep := " "
		if name == "" {
			sep = ""
		} else if r, _ := utf8.DecodeLastRuneInString(name); unicode.Is(unicode.Han, r) {
			sep = ""
		}
		_, err = c.sched.EnqueueDirectWithUpdate(sess, accID, mailproto.BuildMessageInput{
			FromName:       selfName,
			FromEmail:      selfEmail,
			To:             []string{inv.OrganizerEmail},
			Subject:        fmt.Sprintf("%s：%s", subjectLabel[status], inv.Title),
			BodyText:       fmt.Sprintf("%s%s%s会议邀请“%s”。", name, sep, bodyAction[status], inv.Title),
			CalendarICS:    icsReply,
			CalendarMethod: "REPLY",
			InReplyTo:      rfcID,
		}, func(tx *sql.Tx) error {
			return persistCalendarResponse(tx, mailID, accID, inv, updatedJSON)
		})
		if err != nil {
			return search.MeetingInviteDTO{}, err
		}
	} else {
		return search.MeetingInviteDTO{}, apperr.New(apperr.CodeInvalidInput, "无法生成会议回复")
	}

	var dto search.MeetingInviteDTO
	_ = json.Unmarshal(updatedJSON, &dto)
	if dto.Attendees == nil {
		dto.Attendees = []search.AttendeeDTO{}
	}
	return dto, nil
}

func persistCalendarResponse(tx *sql.Tx, mailID, accountID string, inv mailproto.ParsedMeetingInvite, inviteJSON []byte) error {
	attendees, err := json.Marshal(inv.Attendees)
	if err != nil {
		return err
	}
	seq, _ := strconv.Atoi(inv.Sequence)
	res, err := tx.Exec(`UPDATE calendar_events SET rsvp_status=?,attendees_json=?,message_id=?,sequence=?,
		organizer_email=?,updated_at=? WHERE uid=? AND account_id=? AND method='REQUEST'
		AND ((message_id=? AND sequence=?) OR (message_id='' AND organizer_email='' AND start_at=? AND end_at=?))`,
		inv.RSVP, string(attendees), mailID, seq, inv.OrganizerEmail, time.Now().UnixMilli(), inv.UID, accountID,
		mailID, seq, inv.StartAtMs, inv.EndAtMs)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.New(apperr.CodeInvalidInput, "邀请已改期、已取消或不可回复，请打开最新邀请")
	}
	_, err = tx.Exec(`UPDATE messages SET meeting_invite_json=? WHERE id=? AND account_id=?`, string(inviteJSON), mailID, accountID)
	return err
}

func (c *CalendarResponder) ExportICS(sess *profilemgr.Session, mailID, targetPath string) (string, error) {
	var rawSHA, meetJSON string
	if err := sess.DB.QueryRow(`SELECT raw_blob_sha256, meeting_invite_json FROM messages WHERE id=?`,
		strings.TrimSpace(mailID)).Scan(&rawSHA, &meetJSON); err != nil {
		return "", apperr.New(apperr.CodeNotFound, "未找到该会议邀请邮件")
	}
	var rawICS string
	if rawSHA != "" && sess.Blobs != nil {
		if rawBytes, err := sess.Blobs.GetRawEML(rawSHA); err == nil {
			if pMail, pErr := mailproto.ParseRawMessage(rawBytes); pErr == nil {
				rawICS = pMail.RawICS
			}
		}
	}
	if strings.TrimSpace(rawICS) == "" {
		var inv mailproto.ParsedMeetingInvite
		if json.Unmarshal([]byte(meetJSON), &inv) != nil {
			return "", apperr.New(apperr.CodeNotFound, "该邮件不包含可导出的日程")
		}
		var err error
		rawICS, err = mailproto.BuildICSExportPayload(inv)
		if err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(targetPath) == "" {
		expDir := filepath.Join(sess.ProfileDir, "exports")
		_ = os.MkdirAll(expDir, 0o700)
		targetPath = filepath.Join(expDir, fmt.Sprintf("invite-%d.ics", time.Now().Unix()))
	}
	if err := os.WriteFile(targetPath, []byte(rawICS), 0o600); err != nil {
		return "", err
	}
	return targetPath, nil
}
