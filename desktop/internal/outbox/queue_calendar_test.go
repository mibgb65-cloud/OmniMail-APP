package outbox

import (
	"encoding/json"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

func TestComposeCalendarDraftQueuesAndUndoes(t *testing.T) {
	sess := openTestOutboxSession(t)
	var accountID string
	if err := sess.DB.QueryRow(`SELECT id FROM accounts WHERE email='work@company.com'`).Scan(&accountID); err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus()
	var calendarChanges int
	draftCount := -1
	bus.Subscribe(func(name string, payload any) {
		if name == events.MailDelta {
			draftCount = payload.(events.MailDeltaPayload).FolderCounts["drafts"]
		}
		if name == events.CalendarChanged {
			calendarChanges++
		}
	})
	s := NewScheduler(nil, bus)
	start := time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour)
	draft, err := SaveDraft(sess.DB, ComposeDraftState{
		AccountID: accountID, To: []string{"guest@example.test"}, Cc: []string{"optional@example.test"},
		Bcc: []string{"hidden@example.test"}, Subject: "数据审查",
		CalendarInvite: &DraftCalendarInvite{Enabled: true, StartAtMs: start.UnixMilli(), EndAtMs: start.Add(time.Hour).UnixMilli()},
	})
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := GetDraft(sess.DB, draft.ID)
	if err != nil || reopened.CalendarInvite == nil || *reopened.CalendarInvite != *draft.CalendarInvite {
		t.Fatalf("草稿恢复失败：%+v (%v)", reopened.CalendarInvite, err)
	}
	job, err := s.SendDraft(sess, SendDraftRequest{DraftID: draft.ID, MinUndoSeconds: 60})
	if err != nil {
		t.Fatal(err)
	}
	var msgID, source, status, inviteJSON, rawSHA string
	if draftCount != 0 {
		t.Fatalf("入队后的草稿角标应为 0，得到 %d", draftCount)
	}
	if err := sess.DB.QueryRow(`SELECT e.message_id,e.source,e.rsvp_status,m.meeting_invite_json,m.raw_blob_sha256
		FROM calendar_events e JOIN messages m ON m.id=e.message_id WHERE e.account_id=?`, accountID).
		Scan(&msgID, &source, &status, &inviteJSON, &rawSHA); err != nil ||
		msgID != job.MessageID || source != "compose" || status != "organizer" || calendarChanges != 1 {
		t.Fatalf("入队后未同步日程：%s %s %s %d (%v)", msgID, source, status, calendarChanges, err)
	}
	var stored mailproto.ParsedMeetingInvite
	if err := json.Unmarshal([]byte(inviteJSON), &stored); err != nil || stored.Title != draft.Subject {
		t.Fatalf("邀请卡片未关联到邮件：%+v (%v)", stored, err)
	}
	eml, err := sess.Blobs.GetRawEML(rawSHA)
	if err != nil {
		t.Fatal(err)
	}
	mail, err := mailproto.ParseRawMessage(eml)
	if err != nil || mail.RawICS == "" {
		t.Fatalf("队列 MIME 没有会议邀请：%v", err)
	}
	inv, err := mailproto.ParseICSInvite(mail.RawICS, "", "", "")
	if err != nil || inv.Method != "REQUEST" || inv.UID != stored.UID || len(inv.Attendees) != 3 {
		t.Fatalf("邀请 MIME 错误或泄露密送人：%+v (%v)", inv, err)
	}
	if restored, err := s.UndoSend(sess, job.ID); err != nil || restored.CalendarInvite == nil {
		t.Fatalf("撤销未还原会议邀请草稿：%v", err)
	}
	var remaining int
	if draftCount != 1 {
		t.Fatalf("撤销发送后的草稿角标应为 1，得到 %d", draftCount)
	}
	if err := sess.DB.QueryRow(`SELECT count(*) FROM calendar_events`).Scan(&remaining); err != nil || remaining != 0 || calendarChanges != 2 {
		t.Fatalf("撤销应清理日程：%d %d (%v)", remaining, calendarChanges, err)
	}
}
