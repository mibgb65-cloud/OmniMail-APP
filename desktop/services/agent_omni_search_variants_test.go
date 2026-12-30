package services

import (
	"strings"
	"testing"
	"time"
)

func TestOmniSearchDynamicVariants(t *testing.T) {
	for _, tc := range []struct {
		name, goal, args, match, other string
	}{
		{
			"shipping", "K9 项目的船期有没有往后推？",
			`{"query":"K9 船期 延迟","alternatives":[{"term":"船期","variants":["ETD","sailing date"]},{"term":"延迟","variants":["postponed","推迟"]}]}`,
			"K9 sailing date postponed", "K9 ETD unchanged",
		},
		{
			"warranty", "帮我查 K9 的售后换货邮件，西班牙语的也要看。",
			`{"query":"K9 换货","alternatives":[{"term":"换货","variants":["reemplazo","cambio de producto"]}]}`,
			"K9 cambio de producto", "K8 换货",
		},
		{
			"literal", "精确匹配询盘这个词。",
			`{"query":"询盘"}`, "询盘", "RFQ",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOmniFixture(t, false, func(n int, in string) string {
				if n == 1 {
					if !strings.Contains(in, `"alternatives"`) || !strings.Contains(in, `"variants"`) {
						t.Error("模型未收到动态检索参数声明")
					}
					return toolReply(toolRequest{"search_messages", tc.args})
				}
				if n != 2 || !strings.Contains(in, "正确的匹配") || strings.Contains(in, "错误的匹配") {
					t.Error("检索遗漏必要条件或未按模型给出的短语匹配")
				}
				return textReply("已查到 [S1]。")
			})
			_, err := f.sess.DB.Exec(`UPDATE messages SET received_at=?,
 body_text=CASE id WHEN 'one' THEN ? ELSE ? END`, time.Now().UnixMilli()-1000, tc.match+" 正确的匹配", tc.other+" 错误的匹配")
			if err != nil {
				t.Fatal(err)
			}
			req := f.request()
			req.Prompt, req.ApprovalMode = tc.goal, "auto"
			out := f.wait(f.send(req), "completed")
			if out.Progress.Omni.Partial || len(out.Progress.Omni.Sources) != 1 || out.Progress.Omni.Sources[0].ID != "one" {
				t.Fatal(out.Progress.Omni.Trace)
			}
		})
	}
}

func TestOmniSearchStopsAlternatingQueries(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n > 4 {
			t.Error("重复检索未收敛")
			return textReply("停止。")
		}
		if n%2 == 0 {
			return toolReply(toolRequest{"search_messages", `{"query":"样品A"}`})
		}
		return toolReply(toolRequest{"search_messages", `{"query":"发货B"}`})
	})
	req := f.request()
	req.ApprovalMode = "auto"
	final := f.wait(f.send(req), "completed")
	if !final.Progress.Omni.Partial || final.Progress.Omni.Tools != 3 || !strings.Contains(final.Content, "本页 0 封") {
		t.Fatal("没有说明停止检索的范围", final.Content)
	}
}
