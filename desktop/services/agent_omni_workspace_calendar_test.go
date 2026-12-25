package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/omniagent"
)

func TestOmniWorkspaceCalendarReferences(t *testing.T) {
	for _, query := range []toolRequest{
		{"list_calendar_events", `{"startDate":"2027-01-12","endDate":"2027-01-13"}`},
		{"read_business_data", `{"resource":"todos"}`},
	} {
		t.Run(query.name, func(t *testing.T) {
			const uid = "weekly" + "@" + "example.test"
			var ref string
			f := newOmniFixture(t, false, func(n int, input string) string {
				if strings.Contains(input, uid) || strings.Contains(input, "BlockedEvent") {
					t.Error("向模型暴露了日历标识或禁读邮件关联内容")
				}
				if n == 1 {
					return toolReply(query)
				}
				var body struct {
					Messages []struct{ Role, Content string }
				}
				var page struct {
					Events, Items []struct{ UID string }
					UID           string
				}
				if json.Unmarshal([]byte(input), &body) != nil || len(body.Messages) == 0 || json.Unmarshal([]byte(body.Messages[len(body.Messages)-1].Content), &page) != nil {
					t.Error("缺少工具回执")
					return textReply("停止")
				}
				if n == 2 {
					items := append(page.Events, page.Items...)
					if len(items) != 1 || !strings.HasPrefix(items[0].UID, "omni-uid-") {
						t.Error("日程列表未给出单个可操作的代号")
						return textReply("停止")
					}
					ref = items[0].UID
					return toolReply(toolRequest{"upsert_calendar_event", fmt.Sprintf(`{"uid":%q,"accountId":"a","title":"改期","startTime":"2027-01-12T17:00:00+08:00","endTime":"2027-01-12T17:30:00+08:00"}`, ref)})
				}
				if page.UID != ref {
					t.Error("写入回执和列表使用了不同代号")
					return textReply("停止")
				}
				if n == 3 {
					return toolReply(toolRequest{"set_calendar_completed", fmt.Sprintf(`{"uid":%q,"accountId":"a","completed":true}`, page.UID)})
				}
				return textReply("已修改")
			})
			if _, err := f.sess.DB.Exec(`UPDATE calendar_events SET uid=? WHERE uid='event1'; UPDATE messages SET ai_blocked=1 WHERE id='two'; UPDATE calendar_events SET message_id='two',title='BlockedEvent' WHERE uid='event2'`, uid); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.ApprovalMode = "auto"
			p := f.wait(f.send(req), "completed").Progress.Omni
			if p.Tools != 3 || p.Partial {
				t.Fatal(p.Trace)
			}
			f.checkCount("SELECT COUNT(*) FROM calendar_events", 2)
			f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE title='改期' AND completed_at>0", 1)
		})
	}
}

func TestOmniCalendarUIDRejectsLostReference(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"upsert_calendar_event", `{"uid":"[REDACTED_EMAIL]","accountId":"a","title":"误建日程","startTime":"2027-01-12T17:00:00+08:00","endTime":"2027-01-12T17:30:00+08:00"}`})
		}
		return textReply("停止")
	})
	req := f.request()
	req.ApprovalMode = "auto"
	f.wait(f.send(req), "completed")
	f.checkCount("SELECT COUNT(*) FROM calendar_events", 2)
}

func TestOmniWorkspaceCalendarApprovalChanges(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"upsert_calendar_event", `{"uid":"event1","accountId":"a","title":"调整后","startTime":"2027-01-12T17:00:00+08:00","endTime":"2027-01-12T17:30:00+08:00"}`})
		}
		return textReply("已保存日程。")
	})
	out := f.send(f.request())
	first := f.wait(out, "waiting_permission")
	if _, err := f.sess.DB.Exec(`UPDATE calendar_events SET start_at=start_at+10000,location='新地点' WHERE uid='event1'`); err != nil {
		t.Fatal(err)
	}
	f.decide(first, "allow", "")
	next := f.wait(out, "waiting_permission")
	if first.Progress.Omni.Waiting.Detail == next.Progress.Omni.Waiting.Detail || next.Progress.Omni.Seq <= first.Progress.Omni.Seq {
		t.Fatal("未提示更新后的日程")
	}
	f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE title='调整后'", 0)
	f.decide(next, "allow", "")
	f.wait(out, "completed")
	f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE title='调整后' AND location='新地点'", 1)
}

func TestOmniWorkspaceCalendarRemovedAfterPreparation(t *testing.T) {
	f := newOmniFixture(t, false, func(int, string) string { return textReply("结束") })
	op, err := f.svc.mcpMgr.PrepareOmniTool(t.Context(), f.sess, omniagent.WorkspaceCall{
		Name: "upsert_calendar_event", Args: json.RawMessage(`{"uid":"event1","accountId":"a","title":"错误重建","startTime":"2027-01-12T17:00:00+08:00","endTime":"2027-01-12T17:30:00+08:00"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.sess.DB.Exec("DELETE FROM calendar_events WHERE uid='event1'"); err != nil {
		t.Fatal(err)
	}
	if _, err = op.Execute(t.Context()); err == nil {
		t.Error("修改时重新创建了已经删除的日程")
	}
	f.checkCount("SELECT COUNT(*) FROM calendar_events WHERE uid='event1'", 0)
}
