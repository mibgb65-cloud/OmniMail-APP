package services

import (
	"strings"
	"testing"

	"omnimail/internal/config"
)

func TestOmniCitedMailFollowup(t *testing.T) {
	for _, mode := range []string{"implicit", "named", "continue", "revoked", "explicit"} {
		t.Run(mode, func(t *testing.T) {
			const subject = "Atlas-472"
			const question = "Atlas-472的正文和发件人是谁？"
			f := newOmniFixture(t, false, func(n int, input string) string {
				switch n {
				case 1:
					return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc"}`})
				case 2:
					return textReply("目标见 [S1]。")
				}
				preTurn := mode == "named" || mode == "continue" || mode == "revoked"
				if preTurn && n <= 4 {
					if n == 3 {
						if !strings.Contains(input, "M1 · mail id=two") || !strings.Contains(input, "界面自动附带的当前邮件") || strings.Contains(input, "原信内容甲") || strings.Contains(input, "当前无关正文") {
							t.Error("未区分自动附带的当前邮件，或提前暴露正文")
						}
						return toolReply(readFirst)
					}
					if !strings.Contains(input, "当前无关正文") {
						t.Error("未读取当前邮件")
					}
					return textReply("当前邮件见 [M1]。")
				}
				if mode == "explicit" {
					switch n {
					case 3:
						if !strings.Contains(input, "M1 · mail id=two") || strings.Contains(input, "界面自动附带的当前邮件") || strings.Contains(input, "S1 · mail id=one") || strings.Contains(input, "原信内容甲") {
							t.Error("明确选择时应聚焦当前邮件")
						}
						return toolReply(readFirst)
					case 4:
						if !strings.Contains(input, "当前无关正文") {
							t.Error("未读取所选邮件")
						}
						return textReply("已选择 [M1]。")
					}
				}
				if mode == "revoked" {
					if n == 5 {
						if strings.Contains(input, "原信内容甲") || strings.Contains(input, "S1 · mail id=one") || omniPayload(t, input)["上次任务"] != nil {
							t.Error("撤权后仍能关联旧邮件")
						}
						return textReply("请确认目标。")
					}
				}
				if mode == "implicit" {
					switch n {
					case 3:
						if !strings.Contains(input, "S1 · mail id=one") || !strings.Contains(input, "M1 · mail id=two") || !strings.Contains(input, "界面自动附带的当前邮件") || strings.Contains(input, "目标见 [S1]。") || strings.Contains(input, "原信内容甲") || strings.Contains(input, "当前无关正文") {
							t.Error("未自动带入引用目标，提前暴露正文，或把临时检索结果带入记忆")
						}
						if refs := omniFocus(t, input); len(refs) != 1 || refs[0] != "S1" {
							t.Errorf("优先核对的编号错误: %v", refs)
						}
						return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
					case 4:
						if !strings.Contains(input, "原信内容甲") || strings.Contains(input, "当前无关正文") {
							t.Error("未按当前授权重新读取所引用原件")
						}
						return textReply("原信内容甲 [S1]。")
					}
				}
				if mode == "continue" && n >= 7 {
					if n%2 == 1 {
						if !strings.Contains(input, question) || !strings.Contains(input, "S1 · mail id=one") || strings.Contains(input, `"name":"send_draft"`) {
							t.Error("继续时丢失了最近的具体要求、邮件目标或只读限制")
						}
						return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
					}
					return textReply("核实 [S1]。")
				}
				if n%2 == 1 {
					if refs := omniFocus(t, input); len(refs) != 1 || refs[0] != "S1" || !strings.Contains(input, "S1 · mail id=one") || strings.Contains(input, "原信内容甲") {
						t.Errorf("未自动定位引用目标 %v，或提前暴露正文", refs)
					}
					return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
				}
				if !strings.Contains(input, "原信内容甲") {
					t.Error("未重新读取所引用原件")
				}
				return textReply("原信内容甲 [S1]。")
			})
			s := config.LoadProfileSettings(f.sess.ProfileDir)
			s.AiIncludeSenderAndAttachments = true
			if err := config.SaveProfileSettings(f.sess.ProfileDir, s); err != nil {
				t.Fatal(err)
			}
			if _, err := f.sess.DB.Exec(`UPDATE messages SET subject=?,body_text='原信内容甲' WHERE id='one';
 UPDATE messages SET body_text='当前无关正文' WHERE id='two'`, subject); err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.Prompt, req.ApprovalMode = "最早邮件的主题", "auto"
			req.WorkspaceContext.SelectedMailID = "two"
			first := f.send(req)
			f.wait(first, "completed")
			req.SessionID = first.Session.ID
			switch mode {
			case "implicit":
				req.Prompt = "正文内容是什么？"
			case "explicit":
				req = f.request("two")
				req.Prompt, req.ApprovalMode, req.SessionID = "这封邮件呢？", "auto", first.Session.ID
			default:
				req.Prompt = "看当前打开的这封邮件"
				f.wait(f.send(req), "completed")
				req.Prompt = question
			}
			if mode == "revoked" {
				if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='one'`); err != nil {
					t.Fatal(err)
				}
			}
			turn := f.wait(f.send(req), "completed")
			switch mode {
			case "explicit":
				if turn.Content != "已选择 [M1]。" {
					t.Fatal(turn.Content)
				}
				return
			case "revoked":
				if turn.Content != "请确认目标。" {
					t.Fatal(turn.Content)
				}
				return
			}
			if turn.Content != "原信内容甲 [S1]。" || turn.Progress.Omni.Partial {
				t.Fatal("跟进结果无效")
			}
			if mode == "continue" {
				req.Prompt = "继续"
				for range 2 {
					f.wait(f.send(req), "completed")
				}
			}
		})
	}
}
