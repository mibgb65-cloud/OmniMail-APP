package services

import (
	"strings"
	"testing"
	"time"
)

func TestOmniMessageActionAtomic(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"update_messages", `{"mailIds":["one"],"starred":true,"moveToFolder":"archive"}`})
		}
		return textReply("已完成标星并移动邮件。")
	})
	if _, err := f.sess.DB.Exec(`CREATE TRIGGER reject_archive BEFORE UPDATE OF folder ON messages WHEN new.folder='archive' BEGIN SELECT RAISE(ABORT,'test rollback'); END`); err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request())
	turn := f.wait(out, "waiting_permission")
	detail := turn.Progress.Omni.Waiting.Detail
	if !strings.Contains(detail, "标星") || !strings.Contains(detail, "归档") || strings.Contains(detail, "mailIds") {
		t.Error("未显示操作和目标文件夹")
	}
	f.decide(turn, "allow", "")
	turn = f.wait(out, "completed")
	f.checkCount("SELECT COUNT(*) FROM messages WHERE id='one' AND is_starred=0 AND folder='inbox'", 1)
	f.checkCount("SELECT COUNT(*) FROM imap_op_queue", 0)
	if !turn.Progress.Omni.Partial || strings.Contains(turn.Content, "已完成标星") {
		t.Fatal(turn.Content)
	}
}

func TestOmniMessageActionRespectsBlocked(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"update_messages", `{"mailIds":["one","two"],"starred":true}`}, toolRequest{"set_reply_reminder", `{"mailId":"two","days":3}`})
		}
		return textReply("已处理")
	})
	if _, err := f.sess.DB.Exec("UPDATE messages SET ai_blocked=1 WHERE id='two'"); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	turn := f.wait(f.send(req), "completed")
	f.checkCount("SELECT COUNT(*) FROM messages WHERE is_starred=1", 0)
	for _, trace := range turn.Progress.Omni.Trace {
		if trace.Status == "allowed" {
			t.Fatal(trace)
		}
	}
}

func TestOmniMessageActionCancelSnooze(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(toolRequest{"update_messages", `{"mailIds":["one","two"],"read":true,"snoozeUntilMs":0}`})
		}
		return textReply("已更新")
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET folder='snoozed',snooze_until=50000 WHERE id='one'; UPDATE messages SET folder='archive' WHERE id='two'`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	turn := f.wait(f.send(req), "completed")
	if turn.Progress.Omni.Partial {
		t.Fatal(turn.Content)
	}
	f.checkCount("SELECT COUNT(*) FROM messages WHERE id='one' AND folder='inbox' AND snooze_until=0 AND is_unread=0", 1)
	f.checkCount("SELECT COUNT(*) FROM messages WHERE id='two' AND folder='archive' AND is_unread=0", 1)
}

func TestOmniSearchAndArchive(t *testing.T) {
	for _, ref := range []string{"M1", "S1"} {
		t.Run(ref, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, _ string) string {
				switch n {
				case 1:
					return toolReply(toolRequest{"search_messages", `{"query":"carmen食堂 就餐"}`})
				case 2:
					return toolReply(toolRequest{"update_messages", `{"mailIds":["` + ref + `"],"moveToFolder":"archive"}`})
				}
				return textReply("已归档 [" + ref + "]")
			})
			_, err := f.sess.DB.Exec(`UPDATE messages SET sender_name='Carmen', subject='食堂通知',body_text='就餐地点更改',received_at=? WHERE id='two'`, time.Now().Add(-time.Minute).UnixMilli())
			if err != nil {
				t.Fatal(err)
			}
			req := f.request("one")
			if ref == "M1" {
				req = f.request("two")
			}
			req.ApprovalMode = "auto"
			req.Prompt = "查找最新的就餐通知并归档"
			p := f.wait(f.send(req), "completed").Progress.Omni
			if p.Partial || p.Calls != 3 || p.Tools != 2 {
				t.Fatal(p.Trace)
			}
			f.checkCount("SELECT count(*) FROM messages WHERE id='two' AND folder='archive'", 1)
		})
	}
}
