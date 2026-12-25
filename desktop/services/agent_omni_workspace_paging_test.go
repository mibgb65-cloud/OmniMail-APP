package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestOmniWorkspaceMailboxPaging(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"search_mailbox", `{"accountId":"a"}`})
		}
		if n >= 5 {
			if !strings.Contains(input, "最后一段标记") {
				t.Error("无法使用第 11 个来源编号续读原信")
			}
			return textReply("见 [S11]。")
		}
		var request struct {
			Messages []struct{ Role, Content string }
		}
		if json.Unmarshal([]byte(input), &request) != nil || len(request.Messages) == 0 {
			t.Error("缺少工具上下文")
			return textReply("停止")
		}
		last := request.Messages[len(request.Messages)-1]
		var page struct {
			Items      []struct{ ID string }
			NextCursor string
		}
		if last.Role != "tool" || json.Unmarshal([]byte(last.Content), &page) != nil || len(page.Items) != min(5, 13-5*(n-2)) {
			t.Errorf("第 %d 页缺失或被截断，共 %d 项", n-1, len(page.Items))
			return textReply("停止")
		}
		if n == 4 {
			return toolReply(toolRequest{"get_message", `{"mailId":"S11","offset":2500}`})
		}
		if !strings.HasPrefix(page.NextCursor, "omni-cursor-") {
			t.Error("下一页需要当前任务的游标代号")
			return textReply("停止")
		}
		return toolReply(toolRequest{"search_mailbox", fmt.Sprintf(`{"accountId":"a","cursor":%q}`, page.NextCursor)})
	})
	now := time.Now().UnixMilli()
	for i := range 11 {
		_, err := f.sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_name,subject,body_text,sent_at,received_at) VALUES(?,'a','thread','inbox','Private','Private',?,1,?)`, fmt.Sprintf("page-%02d", i), strings.Repeat("合成段落", 700)+"最后一段标记", now-int64(i))
		if err != nil {
			t.Fatal(err)
		}
	}
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if p.Partial || len(p.Sources) != 13 || p.Sources[10].ID != "page-10" || p.Tools != 4 {
		t.Fatal(p.Tools, len(p.Sources), p.Trace)
	}
}

func TestOmniWorkspaceBusinessRows(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, input string) string {
		checkOmniFields(t, input)
		if n == 1 {
			return toolReply(toolRequest{"read_business_data", `{"resource":"mail_participants"}`}, toolRequest{"read_business_data", `{"resource":"agent_turns"}`})
		}
		if strings.Contains(input, "BlockedRow") || !strings.Contains(input, "participant") {
			t.Error("业务数据未按共享范围返回")
		}
		return textReply("已核对")
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='two'; UPDATE message_participants SET role=CASE WHEN message_id='one' THEN 'participant' ELSE 'BlockedRow' END`); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if len(p.Sources) != 1 || p.Sources[0].ID != "one" || p.Sources[0].Read || len(p.Trace) != 2 || p.Trace[0].Status != "allowed" || p.Trace[1].Status != "allowed" {
		t.Fatal(p.Trace)
	}
}

func TestOmniWorkspaceEscapedMailPaging(t *testing.T) {
	body := strings.Repeat("第<一>项：\"价格\" & 日期\n", 380) + "末页数据"
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(workspaceMail)
		}
		var request struct {
			Messages []struct{ Role, Content string }
		}
		if json.Unmarshal([]byte(input), &request) != nil || len(request.Messages) == 0 || n > 12 {
			t.Error("邮件续读未取得进展")
			return textReply("停止")
		}
		var read strings.Builder
		for _, msg := range request.Messages {
			if msg.Role != "tool" {
				continue
			}
			var page struct {
				BodyText           string
				Offset, NextOffset int
				HasMore            bool
			}
			if strings.Contains(msg.Content, "HiddenFile") || !strings.Contains(msg.Content, "att-one") {
				t.Error("读取正文只需附件编号")
			}
			if json.Unmarshal([]byte(msg.Content), &page) != nil || page.Offset != len([]rune(read.String())) {
				t.Error("分页结果或偏移量无效")
				return textReply("停止")
			}
			read.WriteString(page.BodyText)
			if page.HasMore && page.NextOffset != len([]rune(read.String())) {
				t.Error("正文分页不连续")
			}
		}
		if strings.Contains(read.String(), "末页数据") {
			if !strings.Contains(read.String(), body) {
				t.Error("正文片段丢失或重复")
			}
			return textReply("已核对 [S1]。")
		}
		return toolReply(toolRequest{"get_message", fmt.Sprintf(`{"mailId":"S1","offset":%d}`, len([]rune(read.String())))})
	})
	if _, err := f.sess.DB.Exec(`UPDATE messages SET body_text=? WHERE id='one'; INSERT INTO attachments(id,message_id,filename,ext,mime_type,status,size_bytes) VALUES('att-one','one','HiddenFile.txt','txt','text/plain','ready',12)`, body); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.ApprovalMode = "auto"
	turn := f.wait(f.send(req), "completed")
	if turn.Progress.Omni.Partial || turn.Progress.Omni.Tools < 2 || !strings.Contains(turn.Content, "已核对") {
		t.Fatal(turn.Progress.Omni.Trace)
	}
}

func TestOmniWorkspaceConversationLookup(t *testing.T) {
	var peer string
	f := newOmniFixture(t, true, func(n int, input string) string {
		checkOmniFields(t, input)
		if n == 1 {
			return toolReply(toolRequest{"list_conversations", `{"accountId":"a"}`})
		}
		var request struct {
			Messages []struct{ Role, Content string }
		}
		if json.Unmarshal([]byte(input), &request) != nil || len(request.Messages) == 0 {
			t.Error("缺失对话工具请求")
			return textReply("停止")
		}
		last := request.Messages[len(request.Messages)-1]
		var page struct {
			Items            []struct{ PeerKey string }
			Messages         []struct{ ID string }
			HasMoreOlder     bool
			NextBeforeCursor string
		}
		if last.Role != "tool" || json.Unmarshal([]byte(last.Content), &page) != nil {
			t.Errorf("第 %d 步没有可用的对话结果", n)
			return textReply("停止")
		}
		switch n {
		case 2:
			if len(page.Items) != 1 {
				t.Error("联系人对话缺失")
				return textReply("停止")
			}
			peer = page.Items[0].PeerKey
			if peer == "" || strings.Contains(peer, "REDACTED") {
				t.Error("模型无法用已脱敏标识读取对话")
				return textReply("停止")
			}
			return toolReply(toolRequest{"get_conversation", fmt.Sprintf(`{"peerKey":%q,"limit":1}`, peer)})
		case 3:
			if len(page.Messages) != 1 || page.Messages[0].ID != "two" || !page.HasMoreOlder || page.NextBeforeCursor == "" {
				t.Error("首条对话分页不完整")
				return textReply("停止")
			}
			return toolReply(toolRequest{"get_conversation", fmt.Sprintf(`{"peerKey":%q,"limit":1,"beforeCursor":%q}`, peer, page.NextBeforeCursor)})
		case 4:
			if len(page.Messages) != 1 || page.Messages[0].ID != "one" || page.HasMoreOlder {
				t.Error("没有正确读取更早的往来")
			}
		}
		return textReply("核对完成 [S1] [S2]。")
	})
	req := f.request()
	req.ApprovalMode = "auto"
	p := f.wait(f.send(req), "completed").Progress.Omni
	if p.Partial || len(p.Sources) != 2 || p.Tools != 3 {
		t.Fatal(p.Trace)
	}
}
