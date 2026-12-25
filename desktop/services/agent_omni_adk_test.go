package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// 模拟升级前已读取一封信、正等待搜索许可的任务。再次暂停后按原来的 700 字规则恢复旧检索节选。
func TestOmniLegacySearchCheckpoint(t *testing.T) {
	const query = `{"ref":"M1","query":"通知","start":"2027-01-12T00:00:00Z","end":"2027-01-13T00:00:00Z"}`
	body := "通知" + strings.Repeat("甲", 850) + "乙"
	legacy := "S1 · 通知" + strings.Repeat("甲", 697) + "…"
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(readFirst, toolRequest{"search_messages", query}, toolRequest{"request_input", `{"question":"请指定格式"}`})
		}
		if n != 2 || !strings.Contains(in, legacy) || !strings.Contains(in, "简短") || !strings.Contains(in, "14:00") {
			t.Error("未按原始编号和片段继续未完成任务")
		}
		return textReply("已核对 [M1] 和 [S1]。")
	})
	db := f.sess.DB
	if _, err := db.Exec(`UPDATE messages SET body_text=?,received_at=1799712000000 WHERE id='two'`, body); err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request("one"))
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Tools != 1 || turn.Progress.Omni.Waiting.Kind != "search_messages" {
		t.Fatal(turn)
	}
	if _, err := db.Exec(`UPDATE omni_runs SET checkpoint=json_set(json_remove(checkpoint,'$.SearchAsOf'),
 '$.Progress.waiting.detail','在本机搜索正文并发送节选') WHERE id=?`, turn.ID); err != nil {
		t.Fatal(err)
	}
	f.decide(turn, "allow", "")
	turn = f.wait(out, "waiting_permission")
	p := turn.Progress.Omni
	if p.Tools != 1 || len(p.Sources) != 1 || !strings.Contains(p.Waiting.Detail, "发件人、主题和正文") || f.calls.Load() != 1 {
		t.Fatal("旧版授权覆盖了变化后的检索范围", p)
	}
	f.decide(turn, "allow", "")
	turn = f.wait(out, "waiting_input")
	if len(turn.Progress.Omni.Sources) != 2 || turn.Progress.Omni.Tools != 2 || f.calls.Load() != 1 {
		t.Fatal("恢复时重发请求或重放工具", turn)
	}
	raw, _ := json.Marshal(legacy)
	hash := fmt.Sprintf("%x", sha256.Sum256(raw))
	_, err := db.Exec(`UPDATE omni_runs SET checkpoint=json_set(json_remove(checkpoint,'$.Reads."1".Matched','$.Extra[0].MatchTime','$.Extra[0].MatchFolder'),
 '$.Reads."1".Hash',?) WHERE id=?`, hash, turn.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.decide(turn, "answer", "简短")
	final := f.wait(out, "completed")
	if final.Progress.Omni.Partial || len(final.ToolTraces) != 3 || f.calls.Load() != 2 {
		t.Fatal(final)
	}
}

func TestOmniSearchRechecksReceivedAt(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, in string) string {
		if n != 1 {
			t.Error("已移出时间范围的邮件仍被回填")
		}
		return toolReply(toolRequest{"search_messages", `{"query":"改到","days":1}`})
	})
	db := f.sess.DB
	if _, err := db.Exec(`UPDATE messages SET received_at=? WHERE id='two'`, time.Now().Add(-time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request("one"))
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	turn := f.wait(out, "waiting_permission")
	if len(turn.Progress.Omni.Sources) != 2 || turn.Progress.Omni.Waiting.Kind != "model" {
		t.Fatal(turn)
	}
	if _, err := db.Exec(`UPDATE messages SET received_at=1 WHERE id='two'`); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(context.Background(), turn.ID, turn.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("查询结果已变化，仍允许发给模型")
	}
	f.wait(out, "cancelled")
}

func TestOmniADKLongRun(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 23 {
			if strings.Count(in, `"role":"tool"`) != 22 {
				t.Error("多轮调用重复回填或遗漏结果")
			}
			return textReply("核对完毕 [M1]。")
		}
		return toolReply(toolRequest{"read_selected_mail", fmt.Sprintf(`{"ref":"M1","offset":%d}`, n%2)})
	})
	turn := f.wait(f.send(f.request("one")), "completed")
	p := turn.Progress.Omni
	if p.Partial || p.Tools != 22 || p.Calls != 23 || f.calls.Load() != 23 {
		t.Fatal("长任务遇到框架默认轮次上限或额外调用", p)
	}
}
