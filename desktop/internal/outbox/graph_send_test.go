package outbox

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

func TestGraphSendAddsBccOnlyToMicrosoftRequest(t *testing.T) {
	built, err := mailproto.BuildRFC5322(mailproto.BuildMessageInput{
		FromEmail: "sender@example.invalid", To: []string{"to@example.invalid"},
		Bcc: []string{"hidden@example.invalid"}, ExtraHeaders: map[string]string{"bcc": "do-not-include@example.invalid"},
		Subject: "Test", BodyText: "message",
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1.0/me/sendMail" ||
			r.Header.Get("Authorization") != "Bearer fake-graph" || r.Header.Get("Content-Type") != "text/plain" {
			t.Error("请求须使用 Graph sendMail 和单独的发件令牌")
		}
		raw, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, r.Body))
		want := append([]byte("Bcc: <hidden@example.invalid>\r\n"), built.RawBytes...)
		if err != nil || !bytes.Equal(raw, want) {
			t.Error("Graph MIME 必须有且只有出站密送头，并保持原邮件字节不变")
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	if err := submitGraphMail(context.Background(), server.Client(), server.URL+"/v1.0/me/sendMail", "fake-graph", built.RawBytes, built.BccAddrs); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(bytes.ToLower(built.RawBytes), []byte("bcc:")) ||
		bytes.Contains(built.RawBytes, []byte("hidden@example.invalid")) {
		t.Fatal("SMTP 和本地归档原始 MIME 不得含有密送信息")
	}
}

func TestGraphAmbiguousDeliveryIsNotAutoRetried(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	err := submitGraphMail(context.Background(), server.Client(), server.URL, "fake-graph", []byte("Subject: Test\r\n\r\n"), nil)
	if apperr.CodeOf(err) != apperr.CodeDeliveryUnconfirmed || !isPermanentSendError(err) {
		t.Fatal("Graph 受理状态未知时不能自动重投")
	}
	if _, err := graphBccHeader(make([]byte, maxGraphRequestBytes), nil); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("编码后超过上限的邮件应拒绝")
	}
}

func TestReceiveOnlyCannotQueueAndDefaultSenderSkipsIt(t *testing.T) {
	sess := openTestOutboxSession(t)
	only, _, err := accounts.UpsertOAuthAccount(sess.DB, sess.Vault, accounts.ConnectRequest{
		ID: "acc-read-only", Email: "read@example.invalid", Provider: "outlook",
	}, accounts.SendReceiveOnly)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pickInitialAccountID(sess.DB, "", only.ID)
	if err != nil || got == only.ID {
		t.Fatal("仅收件账号不应优先成为发件人")
	}
	_, err = NewScheduler(nil, nil).EnqueueDirect(sess, only.ID, mailproto.BuildMessageInput{
		FromEmail: only.Email, To: []string{"to@example.invalid"}, Subject: "test",
	})
	if apperr.CodeOf(err) != apperr.CodeReceiveOnly {
		t.Fatal("仅收件账号的自动或手动发件不能进入队列")
	}
}
