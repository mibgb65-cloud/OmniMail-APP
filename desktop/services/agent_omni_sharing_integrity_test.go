package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/config"
)

func TestOmniWorkspaceThreadContinuation(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if strings.Contains(input, "private@example.test") {
			t.Error("往来标识泄露原始地址")
		}
		if n == 1 {
			return toolReply(workspaceMail)
		}
		var request struct {
			Messages []struct{ Role, Content string }
		}
		if err := json.Unmarshal([]byte(input), &request); err != nil {
			t.Error(err)
			return textReply("停止")
		}
		var page struct {
			ThreadID, NextCursor string
			Messages             []struct{ ID string }
		}
		var thread string
		for _, msg := range request.Messages {
			if msg.Role != "tool" {
				continue
			}
			page.Messages = nil
			page.NextCursor = ""
			if err := json.Unmarshal([]byte(msg.Content), &page); err != nil {
				t.Error(err)
				return textReply("停止")
			}
			if page.ThreadID != "" {
				thread = page.ThreadID
			}
		}
		if !strings.HasPrefix(thread, "omni-threadId-") {
			t.Error("缺少可续读的代号")
		}
		if n == 3 && (len(page.Messages) != 1 || page.Messages[0].ID != "one" || page.NextCursor == "") {
			t.Error("首封或续读游标不正确")
		}
		if n >= 4 {
			if len(page.Messages) != 1 || page.Messages[0].ID != "two" || page.NextCursor != "" {
				t.Error("往来未正确续读至末尾")
			}
			return textReply("已核实 [S1] [S2]")
		}
		return toolReply(toolRequest{"read_thread", fmt.Sprintf(`{"id":%q,"pageSize":1,"cursor":%q}`, thread, page.NextCursor)})
	})
	_, err := f.sess.DB.Exec(`INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) VALUES('private@example.test','a','示例','',2);
 UPDATE messages SET thread_id='private@example.test'`)
	if err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if p.Partial || len(p.Sources) != 2 || f.calls.Load() != 4 {
		t.Fatal(p.Trace)
	}
}

func TestOmniExpiredReadBeforePendingPreview(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n == 1 {
			return toolReply(workspaceMail, toolRequest{"request_input", `{"question":"请确认回复内容"}`}, previewFirst)
		}
		return textReply("已核对 [M1]")
	})
	req := f.request("one")
	req.ApprovalMode = "auto"
	out := f.send(req)
	pending := f.wait(out, "waiting_input")
	if !pending.Progress.Omni.Sources[0].Read {
		t.Fatal("邮件未读取")
	}
	f.svc.omniReads.Clear()
	f.decide(pending, "answer", "继续")
	p := f.wait(out, "completed").Progress.Omni
	if p.Sources[0].Read || len(p.Replies) != 0 || !p.Partial {
		t.Fatal(p.Trace)
	}
}

func TestOmniWorkspaceFileVersion(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, _ string) string {
		if n > 1 {
			t.Error("恢复时提供了已更换的资料")
		}
		return toolReply(toolRequest{"read_knowledge_file", `{"path":"note.txt"}`}, toolRequest{"request_input", `{"question":"继续吗？"}`})
	})
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{AgentKnowledgeDir: &dir}); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	out := f.send(req)
	turn := f.wait(out, "waiting_input")
	if err := os.WriteFile(path, []byte("modified"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(t.Context(), turn.ID, turn.Progress.Omni.Seq, "answer", "继续"); err == nil {
		t.Fatal("未核对文件指纹")
	}
	f.wait(out, "cancelled")
	f.checkCount("SELECT count(*) FROM mcp_audit_logs WHERE tool_name='read_knowledge_file'", 1)
}

func TestOmniDerivedContentUsesSharingRules(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"read_business_data", `{"resource":"ai_insights"}`}, toolRequest{"read_business_data", `{"resource":"translations"}`})
		}
		if !strings.Contains(in, "fixture-summary") || !strings.Contains(in, "fixture-translator") || strings.Contains(in, "unshared-") {
			t.Error("派生资料的共享范围错误")
		}
		return textReply("已检查记录")
	})
	_, err := f.sess.DB.Exec(`INSERT INTO ai_insights(message_id,model_name,insight_json,chat_turns_json,updated_at)
 VALUES('one','fixture-summary','{"summary":"unshared-analysis"}','[{"content":"unshared-chat"}]',1);
 INSERT INTO mail_translations(mail_id,engine_key,target_lang,provider,subject_translated,segments_json,status,total_segments,completed_segments,updated_at)
 VALUES('one','test','zh','fixture-translator','unshared-title','{"0":"unshared-translation"}','completed',1,1,1)`)
	if err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if p.Partial || len(p.Sources) != 1 || p.Sources[0].Read {
		t.Fatal(p.Trace)
	}
}
