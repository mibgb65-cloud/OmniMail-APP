package services

import (
	"strings"
	"testing"
	"time"
)

func TestOmniSearchFollowup(t *testing.T) {
	for _, mode := range []string{"manual", "legacy", "legacy-misread", "revoked", "unrelated"} {
		t.Run(mode, func(t *testing.T) {
			base := 2
			if mode == "legacy-misread" {
				base = 4
			}
			f := newOmniFixture(t, false, func(n int, input string) string {
				checkOmniFields(t, input)
				switch n {
				case 1:
					return toolReply(toolRequest{"search_messages", `{"query":"橡木"}`})
				case 2:
					return textReply("首次检索答复 [S1]。")
				}
				if mode == "legacy-misread" && n <= 4 {
					if n == 3 {
						return toolReply(readFirst)
					}
					return textReply("已阅读 [M1]。")
				}
				step := n - base
				if step == 1 {
					if mode == "unrelated" {
						if !strings.Contains(input, "阅读当前邮件") || !strings.Contains(input, "M1 · mail id=one") || !strings.Contains(input, "界面自动附带的当前邮件") || strings.Contains(input, "橡木订单编号") {
							t.Error("新话题未保留当前邮件或暴露了未读取的旧邮件正文")
						}
						return textReply("收到。")
					}
					refs := omniFocus(t, input)
					legacy := strings.HasPrefix(mode, "legacy")
					if legacy && (len(refs) != 0 || strings.Contains(input, "M1 · mail id=one")) ||
						!legacy && (len(refs) != 1 || refs[0] != "S1") {
						t.Errorf("追问焦点错误: %v", refs)
					}
					if !strings.Contains(input, "S1 → S1") || !strings.Contains(input, "S1 · mail id=two") || strings.Contains(input, "橡木订单编号") || strings.Contains(input, "首次检索答复") {
						t.Error("追问未自动绑定原目标和编号，提前暴露正文或带入临时结果")
					}
					if strings.HasPrefix(mode, "legacy") && strings.Contains(input, `"name":"send_draft"`) {
						t.Error("旧版超时重查允许了写入")
					}
					return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
				}
				if !strings.Contains(input, "橡木订单编号") {
					t.Error("未按当前授权重新读取上轮原信")
				}
				return textReply("订单见 [S1]。")
			})
			db := f.sess.DB
			if _, err := db.Exec(`UPDATE messages SET body_text='橡木订单编号',received_at=? WHERE id='two'`, time.Now().UnixMilli()-1000); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.Prompt, req.ApprovalMode = "查找橡木订单", "auto"
			first := f.send(req)
			turn := f.wait(first, "completed")
			req = f.request()
			req.SessionID, req.Prompt = first.Session.ID, "哪些还欠一份交期确认？"
			req.WorkspaceContext.SelectedMailID = "one"
			switch mode {
			case "revoked":
				req.Prompt = "继续"
				if _, err := db.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='two'`); err != nil {
					t.Fatal(err)
				}
				if _, err := f.svc.SendTurn(t.Context(), req); err == nil || f.calls.Load() != 2 {
					t.Fatal("撤权后仍接受上一轮来源")
				}
				return
			case "legacy", "legacy-misread":
				if _, err := db.Exec(`UPDATE omni_runs SET status='failed',scope=json_extract(checkpoint,'$.FingerprintScope') WHERE id=?;
 UPDATE agent_turns SET status='failed',content='运行时间已到，请缩小任务范围。' WHERE id=?`, turn.ID, turn.ID); err != nil {
					t.Fatal(err)
				}
				req.Prompt = "继续"
				if mode == "legacy-misread" {
					unrelated := req
					unrelated.Prompt, unrelated.ApprovalMode = "阅读当前邮件", "auto"
					misread := f.send(unrelated)
					f.wait(misread, "completed")
					if _, err := db.Exec(`UPDATE agent_turns SET content='继续' WHERE id=?`, misread.UserTurn.ID); err != nil {
						t.Fatal(err)
					}
				}
			case "unrelated":
				req.Prompt = "阅读当前邮件"
			}
			out := f.send(req)
			if mode == "unrelated" {
				final := f.wait(out, "completed")
				if final.Content != "收到。" {
					t.Fatal(final.Content)
				}
				return
			}
			pending := f.wait(out, "waiting_permission")
			if pending.Progress.Omni.Waiting.Kind != "get_message" {
				t.Fatalf("未确认 get_message: %s", pending.Progress.Omni.Waiting.Kind)
			}
			f.decide(pending, "allow", "")
			if final := f.wait(out, "completed"); final.Progress.Omni.Partial || final.Content != "订单见 [S1]。" {
				t.Fatal("追问未完成")
			}
		})
	}
}
