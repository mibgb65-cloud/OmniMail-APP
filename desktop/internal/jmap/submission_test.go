package jmap

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omnimail/internal/apperr"
)

func TestSendRawEMLChainsImportAndSubmission(t *testing.T) {
	for _, lost := range []bool{false, true} {
		var base string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/session":
				writeJSON(w, fakeSession(base, true))
			case "/upload/a":
				body, _ := io.ReadAll(r.Body)
				if r.Header.Get("Content-Type") != "message/rfc822" || !strings.Contains(string(body), "Message-ID:") {
					t.Error("原始 EML 未上传")
				}
				writeJSON(w, map[string]string{"blobId": "raw", "accountId": "a"})
			case "/api":
				calls := decodeCalls(t, r)
				if len(calls) == 1 && calls[0].Name == "Identity/get" {
					writeJSON(w, Response{[]Invocation{invoke("Identity/get", "identity", map[string]any{
						"list": []Identity{{ID: "i", Email: "user@example.test"}},
					})}})
					return
				}
				if len(calls) != 2 || calls[0].Name != "Email/import" || calls[1].Name != "EmailSubmission/set" {
					t.Error("邮件导入与提交必须同一批请求")
					w.WriteHeader(400)
					return
				}
				var imp struct {
					Emails map[string]struct{ BlobID string }
				}
				var submit struct {
					Create               map[string]EmailSubmission
					OnSuccessUpdateEmail map[string]map[string]any
				}
				_ = json.Unmarshal(calls[0].Args, &imp)
				_ = json.Unmarshal(calls[1].Args, &submit)
				sub := submit.Create["submission"]
				patch := submit.OnSuccessUpdateEmail["#submission"]
				if imp.Emails["draft"].BlobID != "raw" || sub.EmailID != "#draft" || sub.IdentityID != "i" ||
					len(sub.Envelope.RcptTo) != 1 || patch["mailboxIds/sent"] != true || patch["mailboxIds/drafts"] != nil {
					t.Error("提交没有引用导入的邮件或未配置已发送文件夹")
				}
				if lost {
					h, _, _ := w.(http.Hijacker).Hijack()
					h.Close()
					return
				}
				writeJSON(w, Response{[]Invocation{
					invoke("Email/import", "import", map[string]any{"created": map[string]any{"draft": map[string]string{"id": "email"}}}),
					invoke("EmailSubmission/set", "submit", map[string]any{"created": map[string]any{"submission": map[string]string{"id": "submitted"}}}),
					invoke("Email/set", "submit", SetResult{Updated: map[string]any{"email": nil}}),
				}})
			}
		}))
		base = srv.URL
		c, err := Connect(t.Context(), testConfig(base+"/session"))
		if err != nil {
			srv.Close()
			t.Fatal(err)
		}
		result, err := c.SendRawEML(t.Context(), []byte("Message-ID: <test@example.test>\r\n\r\nhello"),
			"user@example.test", []string{"rcpt@example.test"}, "sent", "drafts", "")
		c.Close()
		srv.Close()
		if lost {
			if apperr.CodeOf(err) != apperr.CodeDeliveryUnconfirmed {
				t.Fatal("结果不确定必须阻止自动重发", err)
			}
		} else if err != nil || result != (SendResult{EmailID: "email", IdentityID: "i"}) {
			t.Fatal(result, err)
		}
	}
}
