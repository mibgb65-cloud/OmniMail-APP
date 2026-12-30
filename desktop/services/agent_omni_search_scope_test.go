package services

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestOmniSearchAmbiguousMailbox(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if strings.Contains(in, "unapproved") || strings.Contains(in, "@example.test") {
			t.Error("返回了另一个邮箱的内容或未共享的地址")
		}
		switch n {
		case 1:
			return toolReply(toolRequest{"search_messages", `{"query":"通知"}`})
		case 2:
			if !strings.Contains(in, "请用 ref 指定目标邮箱") {
				t.Error("未告知模型如何消除邮箱歧义")
			}
			return toolReply(toolRequest{"search_messages", `{"query":"通知","ref":"M2","days":2}`})
		}
		if n != 3 || !strings.Contains(in, "M2 · selected-mailbox") {
			t.Error("指定资料后没有使用对应邮箱")
		}
		return textReply("依据 [M2]。")
	})
	now := time.Now().Add(-time.Hour).UnixMilli()
	_, err := f.sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 SELECT 'b','B','B','b@example.test',provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at FROM accounts WHERE id='a';
 INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) VALUES('thread2','b','Subject','Snippet',1);
 INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at) VALUES
 ('selected','b','thread2','inbox','X','x@example.test','通知','selected-mailbox',1,?),
 ('outside','a','thread','inbox','X','x@example.test','通知','unapproved',1,?),
 ('older','b','thread2','inbox','X','x@example.test','通知','unapproved',1,?)`, now, now, now-3*86400000)
	if err != nil {
		t.Fatal(err)
	}
	req := f.request("one", "selected")
	req.WorkspaceContext.References[1].AccountID = "b"
	out := f.send(req)
	turn := f.wait(out, "waiting_permission")
	p := turn.Progress.Omni
	if f.calls.Load() != 2 || p.Tools != 1 || p.Trace[0].Status != "invalid" || !strings.Contains(p.Waiting.Detail, "b@example.test") {
		t.Fatal("多邮箱搜索自动选择了账户", p)
	}
	f.decide(turn, "allow", "")
	final := f.wait(out, "completed")
	if len(final.Progress.Omni.Sources) != 2 || final.Progress.Omni.Sources[1].ID != "selected" || !final.Progress.Omni.Sources[1].Read || f.calls.Load() != 3 {
		t.Fatal(final)
	}
}

func TestOmniSearchLiteralAndRevocation(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, in string) string {
		if n != 1 {
			t.Error("撤权后仍发送了结果")
		}
		return toolReply(toolRequest{"search_messages", `{"query":"%_\\ in:spam","start":"2027-01-12T00:00:00Z","end":"2027-01-13T00:00:00Z"}`})
	})
	_, err := f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_email,subject,body_text,sent_at,received_at) VALUES
 ('literal','a','thread','inbox','a@example.test','in:spam','实际匹配 %_\',1,1799712000000),
 ('wildcard','a','thread','inbox','a@example.test','in:spam','误匹配 abc\',1,1799712000000),
 ('off-topic','a','thread','inbox','a@example.test','题外','%_\',1,1799712000000),
 ('spam','a','thread','spam','a@example.test','in:spam','%_\',1,1799712000000),
 ('trash','a','thread','trash','a@example.test','in:spam','%_\',1,1799712000000),
 ('drafts','a','thread','drafts','a@example.test','in:spam','%_\',1,1799712000000),
 ('outbox','a','thread','outbox','a@example.test','in:spam','%_\',1,1799712000000)`)
	if err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request("one"))
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "search_messages" {
		t.Fatal(turn)
	}
	f.decide(turn, "allow", "")
	turn = f.wait(out, "waiting_permission")
	p := turn.Progress.Omni
	if len(p.Sources) != 2 || p.Sources[1].ID != "literal" || p.Waiting.Kind != "model" {
		t.Fatal("通配符或操作符改变了搜索范围", p)
	}
	if _, err = f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='literal'`); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(context.Background(), turn.ID, p.Seq, "allow", ""); err == nil {
		t.Error("授权已撤销的结果仍可恢复")
	}
	f.wait(out, "cancelled")
}

func TestOmniSearchRenewsChangedGrant(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_messages", `{"query":"通知"}`})
		}
		if n != 2 || !strings.Contains(in, "用户跳过") {
			t.Error("邮箱变化后使用了先前的许可")
		}
		return textReply("已跳过。")
	})
	out := f.send(f.request("one"))
	first := f.wait(out, "waiting_permission")
	if _, err := f.sess.DB.Exec(`UPDATE accounts SET email='new@example.test' WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	f.decide(first, "allow", "")
	turn := f.wait(out, "waiting_permission")
	p := turn.Progress.Omni
	if p.Seq <= first.Progress.Omni.Seq || p.Tools != 0 || f.calls.Load() != 1 || !strings.Contains(p.Waiting.Detail, "new@example.test") {
		t.Fatal("未对新邮箱重新请求许可", p)
	}
	if err := f.svc.ResolveRunDecision(t.Context(), turn.ID, first.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("接受了旧的授权序号")
	}
	f.decide(turn, "deny", "")
	f.wait(out, "completed")
}

func TestOmniSearchMillisecondBoundary(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_messages", `{"query":"通知","start":"2027-01-12T00:00:00.0001Z","end":"2027-01-12T00:00:00.0011Z"}`})
		}
		if n != 2 || strings.Contains(in, "范围外") || !strings.Contains(in, "范围内") {
			t.Error("检索时丢失了起止时间的小数部分")
		}
		return textReply("已核实 [S1]。")
	})
	_, err := f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_email,subject,body_text,sent_at,received_at) VALUES
 ('early','a','thread','inbox','a@example.test','通知','范围外',1,1799712000000),
 ('exact','a','thread','inbox','a@example.test','通知','范围内',1,1799712000001),
 ('late','a','thread','inbox','a@example.test','通知','范围外',1,1799712000002)`)
	if err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request("one"))
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	sources := f.wait(out, "completed").Progress.Omni.Sources
	if len(sources) != 2 || sources[1].ID != "exact" {
		t.Fatal(sources)
	}
}

func TestOmniSearchSkipAcrossTools(t *testing.T) {
	native := toolRequest{"search_messages", `{"query":"通知"}`}
	mailbox := toolRequest{"search_mailbox", `{"query":"更新","accountId":"a"}`}
	all := toolRequest{"search_mailbox", `{"query":"其他"}`}
	for _, tc := range []struct {
		name                 string
		first, second, third toolRequest
	}{
		{"native", native, all, mailbox}, {"workspace", mailbox, native, all}, {"all", all, mailbox, native},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, input string) string {
				if n == 1 {
					return toolReply(tc.first, tc.second, tc.third)
				}
				if strings.Count(input, "用户跳过了这项操作") != 3 {
					t.Error("同一检索范围的跳过决定没有复用")
				}
				return textReply("已跳过")
			})
			out := f.send(f.request("one"))
			turn := f.wait(out, "waiting_permission")
			if turn.Progress.Omni.Waiting.Kind != tc.first.name {
				t.Fatal(turn.Progress.Omni.Waiting)
			}
			f.decide(turn, "deny", "")
			p := f.wait(out, "completed").Progress.Omni
			if p.Tools != 3 || len(p.Sources) != 1 {
				t.Fatal(p.Trace)
			}
			for _, trace := range p.Trace {
				if trace.Status != "denied" {
					t.Fatal(trace)
				}
			}
		})
	}
}
