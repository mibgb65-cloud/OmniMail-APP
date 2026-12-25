package services

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"strings"

	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

func (p *MailPipelineCoordinator) commitCalendarMessage(db *sql.DB, accountID, accountEmail, msgID, sender string, incremental bool) {
	affected, err := persistCalendar(db, accountID, accountEmail, msgID, sender, incremental)
	if err != nil {
		slog.Warn("无法保存邮件日程")
		return
	}
	if affected == "" || p.calendarBus == nil {
		return
	}
	if sess, err := p.mgr.ActiveSession(); err == nil && sess.DB == db {
		p.calendarBus.Emit(events.CalendarChanged, events.CalendarChangedPayload{
			ProfileID: sess.Meta.ID, AccountID: accountID, MessageID: affected,
		})
		if affected != msgID {
			p.calendarBus.Emit(events.MailDelta, events.MailDeltaPayload{UpdatedIDs: []string{affected}})
		}
	}
}

func persistIngestedCalendar(db *sql.DB, accountID, accountEmail, msgID, sender string) (string, error) {
	return persistCalendar(db, accountID, accountEmail, msgID, sender, true)
}

func persistCalendar(db *sql.DB, accountID, accountEmail, msgID, sender string, incremental bool) (string, error) {
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var data string
	if err := tx.QueryRow(`SELECT meeting_invite_json FROM messages WHERE id=? AND account_id=?`, msgID, accountID).Scan(&data); err != nil {
		return "", err
	}
	var inv mailproto.ParsedMeetingInvite
	if data == "" || json.Unmarshal([]byte(data), &inv) != nil {
		return "", nil
	}
	if !incremental {
		if _, err = tx.Exec(`INSERT INTO automation_quiet VALUES ('calendar')`); err != nil {
			return "", err
		}
	}
	affected, err := applyIngestedCalendar(tx, accountID, accountEmail, msgID, sender, inv)
	if err != nil || affected == "" {
		return "", err
	}
	if !incremental {
		if _, err = tx.Exec(`DELETE FROM automation_quiet WHERE reason='calendar'`); err != nil {
			return "", err
		}
	}
	return affected, tx.Commit()
}

func applyIngestedCalendar(tx *sql.Tx, accountID, accountEmail, msgID, sender string, inv mailproto.ParsedMeetingInvite) (string, error) {
	if inv.Method == "REPLY" {
		return mailproto.ApplyCalendarReply(tx, accountID, accountEmail, sender, &inv)
	}
	if (inv.Method == "CANCEL" || inv.Method == "REQUEST") &&
		(inv.OrganizerEmail == "" || !strings.EqualFold(inv.OrganizerEmail, sender)) {
		// 转发的邀请可展示，但不能凭附件自称的 ORGANIZER 更改本地日程。
		return "", nil
	}
	changed, original, err := mailproto.SaveCalendarInvite(tx, accountID, msgID, "ics", &inv)
	if err != nil || !changed {
		return "", err
	}
	if inv.Method == "CANCEL" && original != "" {
		if _, err := tx.Exec(`UPDATE messages SET meeting_invite_json=json_set(meeting_invite_json,
			'$.method','CANCEL','$.rsvp','declined','$.sequence',?)
			WHERE id=? AND json_valid(meeting_invite_json)`, inv.Sequence, original); err != nil {
			return "", err
		}
		return original, nil
	}
	updated, err := json.Marshal(inv)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(`UPDATE messages SET meeting_invite_json=? WHERE id=?`, string(updated), msgID); err != nil {
		return "", err
	}
	return msgID, nil
}
