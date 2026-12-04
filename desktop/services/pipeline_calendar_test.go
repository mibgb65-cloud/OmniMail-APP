package services

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestCalendarIngestLinksMessagesAndHandlesUpdates(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	put := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	put(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,
		smtp_host,smtp_port,smtp_security,created_at) VALUES ('acc','Work','W','org@example.test','imap','IMAP','password',
		'example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`)
	put(`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('t','acc','会议',1)`)
	ingest := func(id, sender, raw string) string {
		t.Helper()
		inv, err := mailproto.ParseICSInvite(raw, "", "org@example.test", "")
		if err != nil || inv == nil {
			t.Fatalf("测试邀请无法解析：%v", err)
		}
		data, _ := json.Marshal(inv)
		put(`INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at,meeting_invite_json)
			VALUES (?,'acc','t','inbox',1,1,?)`, id, string(data))
		affected, err := persistIngestedCalendar(db, "acc", "org@example.test", id, sender)
		if err != nil {
			t.Fatal(err)
		}
		return affected
	}
	in := mailproto.ComposeCalendarInput{
		UID: "test-event", Title: "会议", Sequence: 1,
		StartAtMs: time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC).UnixMilli(),
	}
	in.EndAtMs = in.StartAtMs + time.Hour.Milliseconds()
	request := func() (string, mailproto.ParsedMeetingInvite) {
		t.Helper()
		raw, inv, err := mailproto.BuildICSRequestPayload(in, "Org", "org@example.test", []string{"guest@example.test"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return raw, inv
	}
	old := in
	first, _ := request()
	if got := ingest("first", "org@example.test", first); got != "first" {
		t.Fatalf("日程未关联入库消息：%q", got)
	}
	in.Sequence, in.StartAtMs, in.EndAtMs = 2, in.StartAtMs+2*time.Hour.Milliseconds(), in.EndAtMs+2*time.Hour.Milliseconds()
	moved, inv := request()
	if got := ingest("moved", "org@example.test", moved); got != "moved" {
		t.Fatalf("较高版本没有改期：%q", got)
	}
	if got := ingest("old", "org@example.test", first); got != "" {
		t.Fatalf("旧版本覆盖改期：%q", got)
	}
	reply := mailproto.BuildICSReplyPayload(inv, "Guest", "guest@example.test", "tentative")
	if got := ingest("other", "other@example.test", reply); got != "" {
		t.Fatalf("非参会人能替代回复：%q", got)
	}
	if got := ingest("reply", "guest@example.test", reply); got != "moved" {
		t.Fatalf("答复未更新最新原邀请：%q", got)
	}
	cancel := fmt.Sprintf("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nMETHOD:CANCEL\r\nBEGIN:VEVENT\r\nUID:%s\r\nSEQUENCE:3\r\nORGANIZER:mailto:org@example.test\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n", inv.UID)
	if got := ingest("cancel", "org@example.test", cancel); got != "moved" {
		t.Fatalf("取消未关联原邀请：%q", got)
	}
	var linked, method, rsvp, status string
	var prevStart, prevEnd int64
	if err := db.QueryRow(`SELECT message_id,method,rsvp_status,prev_start_at,prev_end_at,
		json_extract(attendees_json,'$[1].status') FROM calendar_events WHERE uid=?`, inv.UID).
		Scan(&linked, &method, &rsvp, &prevStart, &prevEnd, &status); err != nil || linked != "moved" ||
		method != "CANCEL" || rsvp != "declined" || status != "tentative" || prevStart != old.StartAtMs || prevEnd != old.EndAtMs {
		t.Fatalf("改期、答复或取消状态不正确：%s %s %s %s %d %d (%v)", linked, method, rsvp, status, prevStart, prevEnd, err)
	}
	var previous, cardMethod, cardStatus string
	if err := db.QueryRow(`SELECT json_extract(meeting_invite_json,'$.prevDateTimeText'),
		json_extract(meeting_invite_json,'$.method'), json_extract(meeting_invite_json,'$.attendees[1].status')
		FROM messages WHERE id='moved'`).Scan(&previous, &cardMethod, &cardStatus); err != nil ||
		previous == "" || cardMethod != "CANCEL" || cardStatus != "tentative" {
		t.Fatalf("原邀请卡片未同步：%q %s %s (%v)", previous, cardMethod, cardStatus, err)
	}
}
