package services

import (
	"strings"
	"testing"
	"time"

	"omnimail/internal/mailproto"
)

func TestOmniAvailabilityCalendarBoundaries(t *testing.T) {
	at := func(day, hour, min int) int64 { return time.Date(2027, 1, day, hour, min, 0, 0, time.UTC).UnixMilli() }
	weekly := mailproto.InviteSchedule{Rule: "FREQ=WEEKLY;COUNT=3", Frequency: "WEEKLY"}
	except := weekly
	except.Excluded = []int64{at(12, 6, 0)}
	except.Added = []int64{at(12, 6, 30)}
	for _, tc := range []struct {
		name                     string
		from, to                 int64
		allDay                   bool
		schedule, args, expected string
		conflict                 bool
	}{
		{"all day", at(12, 0, 0), at(13, 0, 0), true, "", freeTime.args, "", true},
		{"weekly", at(5, 6, 0), at(5, 7, 30), false, weekly.JSON(), freeTime.args, "15:30:00+08:00", true},
		{"exception and extra", at(5, 6, 0), at(5, 6, 30), false, except.JSON(), freeTime.args, "14:00:00+08:00", false},
		{"overnight", at(11, 15, 30), at(11, 17, 0), false, "", `{"ref":"M1","start":"2027-01-11T23:30:00+08:00","end":"2027-01-12T02:00:00+08:00","requested":"2027-01-12T00:00:00+08:00","minutes":30}`, "01:00:00+08:00", true},
		{"unknown rule", at(5, 6, 0), at(5, 6, 30), false, `{"rule":"FREQ=UNKNOWN"}`, freeTime.args, "error", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, in string) string {
				if n == 1 {
					return toolReply(toolRequest{"find_free_slots", tc.args})
				}
				if n != 2 || strings.Contains(in, "HiddenMeeting") {
					t.Error("多余请求或日程标题外发")
				}
				return textReply("已核对。")
			})
			_, err := f.sess.DB.Exec(`UPDATE calendar_events SET rsvp_status='declined';`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = f.sess.DB.Exec(`INSERT INTO calendar_events(uid,account_id,title,start_at,end_at,timezone,schedule_json,is_all_day,rsvp_status,updated_at) VALUES('case','a','HiddenMeeting',?,?,'UTC',?,?,'accepted',1)`, tc.from, tc.to, tc.schedule, tc.allDay)
			if err != nil {
				t.Fatal(err)
			}
			out := f.send(f.request("one"))
			f.decide(f.wait(out, "waiting_permission"), "allow", "")
			turn := f.wait(out, "completed")
			sources := turn.Progress.Omni.Sources
			if tc.expected == "error" {
				if len(sources) != 1 || turn.ToolTraces[0].Status != "error" {
					t.Fatal("无法展开的重复事件仍然返回空档", turn)
				}
				return
			}
			if len(sources) != 2 {
				t.Fatal("无日历依据", turn)
			}
			label := sources[1].Label
			if strings.Contains(label, "有安排") != tc.conflict || !strings.Contains(label, tc.expected) {
				t.Fatal(label)
			}
			if tc.allDay && strings.Contains(label, "可选时间") {
				t.Fatal("全天日程仍有空档", label)
			}
			if tc.name == "exception and extra" && strings.Contains(label, "14:30:00") {
				t.Fatal("遗漏补会", label)
			}
		})
	}
}

func TestOmniSearchConfinedToMailbox(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_messages", `{"ref":"M1","start":"2027-01-11T00:00:00Z","end":"2027-01-13T00:00:00Z","query":"资料"}`})
		}
		if strings.Contains(in, "other-mailbox") || !strings.Contains(in, "same-mailbox") {
			t.Error("搜索结果与授权邮箱不符")
		}
		return textReply("依据 [S1]。")
	})
	_, err := f.sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
        SELECT 'b','B','B','b@example.test',provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at FROM accounts WHERE id='a';
        INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) VALUES('thread2','b','Subject','Snippet',1);
        INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at) VALUES
        ('visible','a','thread','inbox','A','a@example.test','test','资料 same-mailbox',1,1799712000000),
        ('invisible','b','thread2','inbox','B','b@example.test','test','资料 other-mailbox',1,1799712000000)`)
	if err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request("one"))
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	final := f.wait(out, "completed").Progress.Omni
	if len(final.Sources) != 2 || final.Sources[1].ID != "visible" {
		t.Fatal(final)
	}
}
