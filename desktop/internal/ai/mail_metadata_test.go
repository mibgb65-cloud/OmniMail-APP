package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/events"
)

func TestSharedMetadataSelection(t *testing.T) {
	sess, s := setupMailActions(t)
	for _, stmt := range []string{
		`INSERT INTO contacts(id,name,email,note,updated_at) VALUES('co','通讯录姓名','primary@example.org','私有备注',1)`,
		`INSERT INTO contact_aliases(email,contact_id) VALUES('alice@example.com','co')`,
		`UPDATE messages SET sent_at=1735819200000,
    to_json='[{"email":"bravo@example.org","name":"收件姓名"},{"email":"localpart@example.org","name":"localpart"}]',
    cc_json='[{"email":"cc@example.org","name":"抄送姓名"},{"email":"two@example.org","name":"two@example.org"}]',
    bcc_json='[{"email":"secret@example.org","name":"隐藏姓名"}]',raw_headers='X-Priority: 1 (Highest)
X-Other: 不相关标记
' WHERE id='mail-a'`,
	} {
		if _, err := sess.DB.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	checks := []struct {
		key  *bool
		want string
	}{
		{&s.AiIncludeSenderAndAttachments, "邮件主题: Note"},
		{&s.AiIncludeSenderName, "发件人姓名: 通讯录姓名"},
		{&s.AiIncludeRecipientNames, "收件人姓名: 收件姓名"},
		{&s.AiIncludeCcNames, "抄送人姓名: 抄送姓名"},
		{&s.AiIncludeSentAt, "发送时间: " + time.UnixMilli(1735819200000).Format(time.RFC3339)},
		{&s.AiIncludePriority, "邮件优先级: 高"},
	}
	for _, check := range checks {
		*check.key = true
		got, err := PrepareMailContext(t.Context(), sess.DB, s, "mail-a", true, false)
		if err != nil || got != check.want+"\n正文内容:\n正文" {
			t.Fatalf("所选字段未单独生效，字段 %s，错误 %v", check.want, err)
		}
		*check.key = false
	}
	for _, check := range checks {
		*check.key = true
	}
	got, err := PrepareMailContext(t.Context(), sess.DB, s, "mail-a", false, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range checks {
		if !strings.Contains(got, check.want) {
			t.Errorf("自动摘要缺少选中项 %s", check.want)
		}
	}
	for _, excluded := range []string{"@", "隐藏姓名", "私有备注", "不相关标记", "localpart", "Highest"} {
		if strings.Contains(got, excluded) {
			t.Errorf("发送了范围外的 %s", excluded)
		}
	}
}

func TestSharingChangesFilterModelHistory(t *testing.T) {
	sess, s := setupMailActions(t)
	bus := events.NewBus()
	gw := NewGateway(bus)
	done := make(chan string, 1)
	bus.Subscribe(func(name string, payload any) {
		switch name {
		case events.AiDone:
			done <- ""
		case events.AiError:
			done <- payload.(events.AiErrorPayload).Message
		}
	})
	sent := make(chan []ChatMessage, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []ChatMessage }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		sent <- req.Messages
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"收到\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	s.AiBaseURL = server.URL
	for i, tc := range []struct {
		sender, history bool
		count           int
	}{{true, true, 2}, {true, true, 4}, {false, true, 2}, {false, false, 2}, {false, true, 4}} {
		s.AiIncludeSenderName, s.AiIncludeChatHistory = tc.sender, tc.history
		saveActionSettings(t, sess, s)
		if _, err := gw.AskMailStream(sess, AskMailRequest{MailID: "mail-a", Question: fmt.Sprintf("问题%d", i), ConsentConfirmed: true}); err != nil {
			t.Fatal(err)
		}
		select {
		case failure := <-done:
			if failure != "" {
				t.Fatal(failure)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("问答未完成")
		}
		msgs := <-sent
		if len(msgs) != tc.count || strings.Contains(msgs[0].Content, "Alice") != tc.sender {
			t.Fatalf("第 %d 次请求与选择的字段或历史范围不符", i)
		}
		if i == 4 && msgs[1].Content != "问题2" {
			t.Fatal("关闭历史时的问答被重新发送")
		}
	}
	if !(storedChatTurn{IncludesSubject: new(bool)}).matchesScope(sharingScope(config.DefaultAppSettings())) {
		t.Fatal("旧版仅正文的问答应兼容")
	}
}
