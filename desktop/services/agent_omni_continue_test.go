package services

import (
	"strings"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

func TestOmniContinueEarlierQuestion(t *testing.T) {
	const question = "Atlas-472 的正文呢？"
	f := newOmniFixture(t, false, func(n int, input string) string {
		switch n {
		case 1:
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a","order":"asc","pageSize":1}`})
		case 2:
			return textReply("原始目标 [S1]。")
		case 3, 5, 7:
			return toolReply(readFirst)
		case 4, 6, 8:
			return textReply("历史提示。")
		case 9:
			for field, want := range map[string]bool{question: true, "S1 · mail id=one": true, "id=two": false, `"name":"send_draft"`: false} {
				if strings.Contains(input, field) != want {
					t.Errorf("旧版续接的字段 %q 出现情况应为 %v", field, want)
				}
			}
			return toolReply(toolRequest{"get_message", `{"mailId":"S1"}`})
		}
		return textReply("核对完成 [S1]。")
	})
	s := config.LoadProfileSettings(f.sess.ProfileDir)
	s.AiIncludeSenderAndAttachments = true
	if err := config.SaveProfileSettings(f.sess.ProfileDir, s); err != nil {
		t.Fatal(err)
	}
	if _, err := f.sess.DB.Exec(`UPDATE messages SET subject='Atlas-472' WHERE id='one'`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.Prompt, req.ApprovalMode = "最早的邮件主题", "auto"
	first := f.send(req)
	f.wait(first, "completed")
	req.SessionID, req.WorkspaceContext.SelectedMailID = first.Session.ID, "two"
	req.Prompt = question
	last := f.wait(f.send(req), "completed").ID
	for range 2 {
		req.Prompt = "查看当前邮件"
		out := f.send(req)
		turn := f.wait(out, "completed")
		if turn.Content != "历史提示。" || turn.Progress.Omni.Partial {
			t.Fatalf("旧版续接记录未正常完成: %+v", turn.Progress.Omni)
		}
		if _, err := f.sess.DB.Exec(`UPDATE agent_turns SET content='继续' WHERE id=?`, out.UserTurn.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := f.sess.DB.Exec(`UPDATE omni_runs SET checkpoint=json_set(checkpoint,'$.Progress.partial',json('true'),
 '$.Followup',json_object('LastID',?,'GoalID',?)) WHERE id=?`, last, last, turn.ID); err != nil {
			t.Fatal(err)
		}
		saved, err := omniagent.Load(f.sess.DB, turn.ID)
		if err != nil || saved.Prompt != "继续" || saved.Followup == nil || saved.Followup.LastID != last {
			t.Fatal("未生成旧版续接记录", err)
		}
		last = turn.ID
	}
	req.Prompt = "继续"
	if turn := f.wait(f.send(req), "completed"); turn.Progress.Omni.Partial || turn.Content != "核对完成 [S1]。" {
		t.Fatal("续接没有完成")
	}
}
