package outbox

import (
	"database/sql"
	"encoding/json"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func prepareDraftCalendar(draft ComposeDraftState, input *mailproto.BuildMessageInput) (*mailproto.ParsedMeetingInvite, error) {
	if draft.CalendarInvite == nil || !draft.CalendarInvite.Enabled {
		return nil, nil
	}
	in := *draft.CalendarInvite
	if strings.TrimSpace(in.Title) == "" {
		in.Title = draft.Subject
	}
	raw, invite, err := mailproto.BuildICSRequestPayload(in, input.FromName, input.FromEmail, input.To, input.Cc)
	if err != nil {
		return nil, apperr.New(apperr.CodeInvalidInput, err.Error())
	}
	input.CalendarICS, input.CalendarMethod = raw, "REQUEST"
	return &invite, nil
}

func saveQueuedCalendar(tx *sql.Tx, accountID, messageID string, invite *mailproto.ParsedMeetingInvite) error {
	mailproto.CheckCalendarConflict(tx, accountID, invite)
	saved, _, err := mailproto.SaveCalendarInvite(tx, accountID, messageID, "compose", invite)
	if err != nil {
		return err
	}
	if !saved {
		return apperr.New(apperr.CodeInvalidInput, "会议邀请标识已存在或版本未更新")
	}
	data, err := json.Marshal(invite)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE messages SET meeting_invite_json=? WHERE id=?`, string(data), messageID)
	return err
}

func (s *Scheduler) emitCalendarChanged(sess *profilemgr.Session, accountID, msgID string) {
	if s.bus != nil {
		s.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{
			ProfileID: sess.Meta.ID, AccountID: accountID, MessageID: msgID,
		})
	}
}

func (s *Scheduler) removeQueuedCalendar(sess *profilemgr.Session, accountID, msgID string) {
	res, err := sess.DB.Exec(`DELETE FROM calendar_events WHERE account_id=? AND message_id=? AND source='compose'`, accountID, msgID)
	if err == nil {
		if n, _ := res.RowsAffected(); n != 0 {
			s.emitCalendarChanged(sess, accountID, msgID)
		}
	}
}
