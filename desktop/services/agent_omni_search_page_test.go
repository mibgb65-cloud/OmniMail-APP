package services

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestOmniSearchInquiryPages(t *testing.T) {
	const synonyms = `"alternatives":[{"term":"询盘","variants":["询价","报价","RFQ","inquiry","enquiry","quotation"]}]`
	for _, mode := range []string{"same-run", "followup"} {
		t.Run(mode, func(t *testing.T) {
			cursor := regexp.MustCompile(`pg_[0-9a-f]{20}`)
			f := newOmniFixture(t, false, func(n int, in string) string {
				checkOmniFields(t, in)
				if strings.Contains(in, "无关邮件") || strings.Contains(in, "未授权邮件") {
					t.Error("扩大时间范围时丢失了过滤条件")
				}
				switch n {
				case 1:
					find := toolRequest{"search_messages", `{"query":"Atlas询盘",` + synonyms + `}`}
					return toolReply(find, find)
				case 2:
					if !strings.Contains(in, "没有可共享的匹配结果") || !strings.Contains(in, "与先前结果相同") {
						t.Error("未复用空结果")
					}
					return toolReply(toolRequest{"search_messages", `{"query":"Atlas询盘","history":true,` + synonyms + `}`})
				case 3:
					if !strings.Contains(in, "采购方6") || !strings.Contains(in, "采购方2") || strings.Contains(in, "采购方1") {
						t.Error("中英文询盘首批结果错误")
					}
					if mode == "followup" {
						return textReply("本页见 [S1]。")
					}
				}
				if n == 3 || mode == "followup" && n == 4 {
					next := cursor.FindString(in)
					if next == "" {
						t.Error("未提供游标")
						return textReply("缺少游标")
					}
					return toolReply(toolRequest{"search_messages", fmt.Sprintf(`{"query":"Atlas询盘","cursor":"%s"}`, next)})
				}
				if !strings.Contains(in, "采购方1") || !strings.Contains(in, "S6 ·") || !strings.Contains(in, "本页 1 封") {
					t.Error("翻页未按原条件继续")
				}
				return textReply("更早的邮件见 [S6]。")
			})
			for i, topic := range []string{"RFQ", "询价", "报价", "Inquiry", "Enquiry", "Quotation"} {
				_, err := f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_email,subject,body_text,sent_at,received_at)
 VALUES(?,'a','thread','inbox','atlas@example.test',?,?,1,1)`, fmt.Sprintf("mail%d", i), topic, fmt.Sprintf("采购方%d", i+1))
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := f.sess.DB.Exec(`UPDATE messages SET body_text='RFQ 无关邮件',received_at=2 WHERE id='one';
 UPDATE messages SET body_text='Atlas RFQ 未授权邮件',ai_blocked=1 WHERE id='two'`); err != nil {
				t.Fatal(err)
			}
			req := f.request("one")
			req.Prompt, req.ApprovalMode = "搜索 Atlas 客户询盘的邮件", "auto"
			out := f.send(req)
			final := f.wait(out, "completed")
			if !strings.Contains(final.Progress.Omni.Trace[1].Summary, "已复用") {
				t.Error("重复检索记录缺失")
			}
			if mode == "followup" {
				req = f.request()
				req.Prompt, req.SessionID, req.ApprovalMode = "下一页", out.Session.ID, "auto"
				req.WorkspaceContext.SelectedMailID = "one"
				final = f.wait(f.send(req), "completed")
			}
			if final.Progress.Omni.Partial || final.Content != "更早的邮件见 [S6]。" {
				t.Fatal("续页异常", final.Progress.Omni.Trace)
			}
		})
	}
}

func TestOmniSearchRelatedConsent(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_messages", `{"query":"询盘","alternatives":[{"term":"询盘","variants":["询价","rfq"]}],"history":true}`})
		}
		if !strings.Contains(input, "询价明细") {
			t.Error("未查到相关词")
		}
		return textReply("已查到 [S1]。")
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET body_text='询价明细',received_at=? WHERE id='two'`, time.Now().AddDate(0, -3, 0).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request("one"))
	pending := f.wait(out, "waiting_permission")
	for _, want := range []string{"team@example.test", "全部已同步历史", "rfq", "询价"} {
		if !strings.Contains(pending.Progress.Omni.Waiting.Detail, want) {
			t.Fatal("未展示实际检索范围", want)
		}
	}
	f.decide(pending, "allow", "")
	f.wait(out, "completed")
}
