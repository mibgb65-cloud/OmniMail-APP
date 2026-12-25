package services

import (
	"strings"
	"testing"

	"omnimail/internal/automation"
)

func TestSemanticFilterGatesActionsAndHonorsConsent(t *testing.T) {
	for _, test := range []struct {
		reply, status  string
		calls, starred int
	}{{"NO", "skipped", 1, 0}, {"YES", "completed", 3, 1}, {"可能", "failed", 1, 0}} {
		t.Run(test.reply, func(t *testing.T) {
			f := newOmniFixture(t, true, func(n int, body string) string {
				if n == 1 {
					if strings.Contains(body, "后续任务") || strings.Contains(body, `"tools":[`) || !strings.Contains(body, "有会议") {
						t.Error("筛选请求内容或权限不正确")
					}
					return textReply(test.reply)
				}
				return textReply("已核对")
			})
			task, err := f.svc.SaveAutomation("personal", automation.Task{Engine: "omni", Enabled: true, Name: "会议", Prompt: "执行后续任务", Workflow: &automation.Workflow{Event: "manual", Semantic: "有会议", Actions: []automation.Action{{Type: "agent"}, {Type: "star"}}}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.svc.RunAutomationSelection("personal", task.ID, task.Revision, []string{"one"}); err != nil {
				t.Fatal(err)
			}
			// 首次使用纯文本模型，工具探测后带上授权原文再请求一次。
			for i := 0; i < test.calls; i++ {
				run := awaitRun(t, f.svc, "waiting_permission")
				if f.calls.Load() != int32(i) {
					t.Fatal("确认前请求了模型", f.calls.Load())
				}
				turns, err := f.svc.GetSessionTurns(run.SessionID)
				if err != nil || len(turns) != 2 {
					t.Fatal(err)
				}
				f.decide(turns[1], "allow", "")
			}
			run := awaitRun(t, f.svc, test.status)
			if test.status == "skipped" && run.Reason != "semantic" {
				t.Fatal(run)
			}
			var star int
			if err := f.sess.DB.QueryRow("SELECT is_starred FROM messages WHERE id='one'").Scan(&star); err != nil || star != test.starred || f.calls.Load() != int32(test.calls) {
				t.Fatal(err, star, f.calls.Load())
			}
		})
	}
}
