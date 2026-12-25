package services

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"omnimail/internal/omniagent"
)

func TestOmniSearchLatestShared(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, in string) string {
		for _, hidden := range []string{"Hidden", "@example.test", "不应提供", "不相关的原文", "敏感内容"} {
			if strings.Contains(in, hidden) {
				t.Errorf("检索泄露未共享的字段 %s", hidden)
			}
		}
		if n == 1 {
			return toolReply(toolRequest{"search_messages", `{"query":"alex食堂 就餐"}`})
		}
		if n != 2 || !strings.Contains(in, "S1 ·") || !strings.Contains(in, "就餐时间有变") || !strings.Contains(in, "S5 ·") {
			t.Error("未回填最新可共享的消息和命中片段")
		}
		return textReply("请看最新公告 [S1]。")
	})
	db := f.sess.DB
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE messages SET body_text='不相关的原文' WHERE id='one'`)
	now := time.Now().Add(-time.Minute).UnixMilli()
	insert := func(id, sender, email, body string, at int64) {
		exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at)
 VALUES(?,'a','thread','inbox',?,?,'Hidden 食堂公告',?,1,?)`, id, sender, email, body, at)
	}
	for i := 0; i < 7; i++ {
		insert(fmt.Sprintf("private%d", i), "Alex", "hidden@example.test", "就餐 敏感内容", now)
	}
	exec(`UPDATE messages SET security_json='{"level":"danger"}' WHERE id LIKE 'private%'`)
	exec(`UPDATE messages SET ai_blocked=1 WHERE id='private0'`)
	exec(`UPDATE messages SET security_json='',subject='食堂登录验证码' WHERE id='private1'`)
	insert("newest", "AlEx Hidden", "hidden@example.test", strings.Repeat("正文", 4200)+"就餐时间有变", now-1)
	for i := 1; i <= 4; i++ {
		insert(fmt.Sprintf("other%d", i), "Hidden", "alex@example.test", "就餐安排", now-2)
	}
	exec(`INSERT INTO messages_fts(message_id,subject,sender_name,sender_email,body_text)
 SELECT id,subject,sender_name,sender_email,body_text FROM messages WHERE id='other1'`)
	insert("no-sender", "Hidden", "other@example.test", "就餐 不应提供", now)
	insert("oldest", "Alex", "other@example.test", "就餐 不应提供", now-3)
	req := f.request("one")
	req.Prompt = "找出关于alex食堂就餐的最新消息"
	out := f.send(req)
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	turn := f.wait(out, "waiting_permission")
	p := turn.Progress.Omni
	if p.Waiting.Kind != "search_messages" || p.Tools != 0 || len(p.Sources) != 1 || p.Sources[0].Read || f.calls.Load() != 1 {
		t.Fatal("未审批即执行了搜索或读取了无关邮件", p)
	}
	run, err := omniagent.Load(db, turn.ID)
	if err != nil || len(run.Rounds) != 1 || len(run.Rounds[0].Calls) != 1 {
		t.Fatal("缺少检索检查点", err)
	}
	var window struct{ Start, End, Ref string }
	if err = json.Unmarshal(run.Rounds[0].Calls[0].Args, &window); err != nil || window.Ref != "M1" {
		t.Fatal("未固定所选邮箱", err)
	}
	from, _ := time.Parse(time.RFC3339, window.Start)
	to, _ := time.Parse(time.RFC3339, window.End)
	if to.Sub(from) != 30*24*time.Hour || to.UnixMilli() != run.SearchAsOf {
		t.Fatal("默认时间范围无效", window)
	}
	for _, want := range []string{"team@example.test", "alex 食堂 就餐", window.Start, window.End, "发件人", "主题", "正文"} {
		if !strings.Contains(p.Waiting.Detail, want) {
			t.Fatal("授权缺少实际查询条件", want)
		}
	}
	insert("later", "Alex", "other@example.test", "就餐 不应提供", to.UnixMilli())
	f.decide(turn, "allow", "")
	turn = f.wait(out, "waiting_permission")
	p = turn.Progress.Omni
	if p.Waiting.Kind != "model" || f.calls.Load() != 1 || p.Tools != 1 || len(p.Sources) != 6 {
		t.Fatal("搜索后必须等待第二次出站授权", p)
	}
	var ids []string
	for _, src := range p.Sources[1:] {
		ids = append(ids, src.ID)
	}
	if !slices.Equal(ids, []string{"newest", "other4", "other3", "other2", "other1"}) {
		t.Fatal("搜索顺序或收件时间边界不正确", ids)
	}
	var saved string
	if err = db.QueryRow(`SELECT checkpoint FROM omni_runs WHERE id=?`, turn.ID).Scan(&saved); err != nil || strings.Contains(saved, "就餐时间有变") {
		t.Fatal("检索正文进入检查点", err)
	}
	insert("arrived", "Alex", "other@example.test", "就餐 不应提供", now)
	f.decide(turn, "allow", "")
	final := f.wait(out, "completed")
	if final.Progress.Omni.Partial || final.Progress.Omni.Tools != 1 || f.calls.Load() != 2 || final.Content != "请看最新公告 [S1]。" {
		t.Fatal(final)
	}
	if err = db.QueryRow(`SELECT memory FROM omni_runs WHERE id=?`, turn.ID).Scan(&saved); err != nil || saved != "" {
		t.Fatal("临时授权的检索被加入会话记忆", err)
	}
}

func TestOmniSearchDeniedInBatch(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_messages", `{"query":"食堂","days":2}`},
				toolRequest{"search_messages", `{"query":"食堂","ref":"M2"}`}, readFirst, previewFirst)
		}
		if n != 2 || strings.Count(in, "用户跳过了这项操作") != 2 || !strings.Contains(in, "14:00") {
			t.Error("同邮箱的搜索跳过决定与后续工具没有各自回填")
		}
		return textReply("已跳过搜索。")
	})
	out := f.send(f.request("one", "two"))
	turn := f.wait(out, "waiting_permission")
	p := turn.Progress.Omni
	if p.Tools != 0 || p.Waiting.Kind != "search_messages" || len(p.Replies) != 0 || p.Sources[0].Read || len(p.Sources) != 2 {
		t.Fatal("同批后续调用越过暂停点", p)
	}
	f.decide(turn, "deny", "")
	turn = f.wait(out, "completed")
	p = turn.Progress.Omni
	if len(p.Sources) != 2 || p.Tools != 4 || len(p.Trace) != 4 || len(p.Replies) != 1 || !p.Sources[0].Read || f.count("drafts") != 0 {
		t.Fatal("跳过后错误执行搜索、重放或写入", p)
	}
	for i, want := range []string{"denied", "denied", "allowed", "allowed"} {
		if p.Trace[i].Status != want {
			t.Fatal(p.Trace)
		}
	}
}
