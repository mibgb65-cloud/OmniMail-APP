package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

type omniFixture struct {
	t     *testing.T
	svc   *AgentService
	sess  *profilemgr.Session
	calls atomic.Int32
}

type toolRequest struct{ name, args string }

func toolReply(calls ...toolRequest) string {
	var tools []any
	for i, c := range calls {
		tools = append(tools, map[string]any{"id": fmt.Sprintf("call-%d", i), "type": "function", "function": map[string]string{"name": c.name, "arguments": c.args}})
	}
	data, _ := json.Marshal(tools)
	return fmt.Sprintf(`{"choices":[{"finish_reason":"tool_calls","message":{"tool_calls":%s}}]}`, data)
}

func textReply(text string) string {
	data, _ := json.Marshal(text)
	return fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"content":%s}}],"usage":{"total_tokens":10} }`, data)
}

func omniPayload(t *testing.T, input string) map[string]any {
	t.Helper()
	var req struct {
		Messages []struct{ Role, Content string }
	}
	if err := json.Unmarshal([]byte(input), &req); err != nil {
		t.Fatal(err)
	}
	for _, msg := range req.Messages {
		if msg.Role != "user" || !strings.HasPrefix(strings.TrimSpace(msg.Content), "{") {
			continue
		}
		var data map[string]any
		if json.Unmarshal([]byte(msg.Content), &data) == nil && data["用户要求"] != nil {
			return data
		}
	}
	t.Fatal("缺少智能体请求数据")
	return nil
}

func omniPrior(t *testing.T, input string) map[string]any {
	t.Helper()
	prior, _ := omniPayload(t, input)["上次任务"].(map[string]any)
	if prior == nil {
		t.Fatal("缺少自动承接的上次任务")
	}
	return prior
}

func omniFocus(t *testing.T, input string) []string {
	t.Helper()
	items, _ := omniPrior(t, input)["优先核对的本次编号"].([]any)
	var refs []string
	for _, item := range items {
		if ref, ok := item.(string); ok {
			refs = append(refs, ref)
		}
	}
	return refs
}

func newOmniFixture(t *testing.T, confirm bool, reply func(int, string) string) *omniFixture {
	t.Helper()
	return newOmniHTTPFixture(t, confirm, func(w http.ResponseWriter, n int, input string) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, reply(n, input))
	})
}

func newOmniHTTPFixture(t *testing.T, confirm bool, handle func(http.ResponseWriter, int, string)) *omniFixture {
	t.Helper()
	svc, sess, _ := testAutomations(t)
	f := &omniFixture{t: t, svc: svc, sess: sess}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/models" {
			handle(w, 0, "")
			return
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		handle(w, int(f.calls.Add(1)), string(data))
	}))
	t.Cleanup(server.Close)
	s := config.DefaultAppSettings()
	s.AiEnabled, s.AiRequireConfirmEachTime = true, confirm
	s.AiProvider, s.AiBaseURL, s.AiModel = "custom", server.URL, "fixture"
	s.AiPersonalMemory = "先说结论"
	if err := config.SaveProfileSettings(sess.ProfileDir, s); err != nil {
		t.Fatal(err)
	}
	_, err := sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES('a','Test','T','team@example.test','imap','IMAP','password','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO threads(id,account_id,subject,snippet,last_msg_at) VALUES('thread','a','Subject','Snippet',1);
 INSERT INTO messages(id,account_id,thread_id,folder,sender_name,sender_email,subject,body_text,sent_at,received_at)
 VALUES ('one','a','thread','inbox','HiddenName','alice@example.test','HiddenSubject','2027年1月12日北京时间14:00开会，半小时',1,1),
 ('two','a','thread','inbox','HiddenName','alice@example.test','HiddenSubject','改到北京时间15:00，时长不变。',2,2)`)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2027, 1, 12, 14, 0, 0, 0, time.FixedZone("CST", 8*3600))
	at := func(minutes int) int64 { return start.Add(time.Duration(minutes) * time.Minute).UnixMilli() }
	_, err = sess.DB.Exec(`INSERT INTO calendar_events(uid,account_id,title,start_at,end_at,rsvp_status,updated_at) VALUES
 ('event1','a','HiddenMeeting',?,?,'accepted',1),('event2','a','HiddenMeeting',?,?,'accepted',1)`, at(0), at(90), at(120), at(150))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *omniFixture) request(ids ...string) SendAgentTurnRequest {
	w := &mcpserver.WorkspaceContextDTO{ProfileID: f.sess.Meta.ID, Screen: "mail"}
	for _, id := range ids {
		w.References = append(w.References, mcpserver.WorkspaceReference{Kind: "mail", ID: id, AccountID: "a"})
	}
	return SendAgentTurnRequest{Engine: "omni", Prompt: "查一下是否有空，帮我拟个回复", WorkspaceContext: w}
}

func (f *omniFixture) send(req SendAgentTurnRequest) SendAgentTurnResponse {
	f.t.Helper()
	out, err := f.svc.SendTurn(context.Background(), req)
	if err != nil {
		f.t.Fatal(err)
	}
	return out
}

func (f *omniFixture) wait(out SendAgentTurnResponse, status string) agentharness.AgentTurnDTO {
	f.t.Helper()
	var turn agentharness.AgentTurnDTO
	for deadline := time.Now().Add(6 * time.Second); time.Now().Before(deadline); {
		if !f.svc.sessionBusy(out.Session.ID) {
			turns, err := f.svc.GetSessionTurns(out.Session.ID)
			if err != nil {
				f.t.Fatal(err)
			}
			for _, item := range turns {
				if item.ID == out.AssistantTurn.ID {
					turn = item
				}
			}
			if turn.Status == status && turn.Progress != nil && turn.Progress.Omni != nil {
				return turn
			}
			if turn.Status != "running" {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	f.t.Fatalf("want %s, got %+v after %d model requests", status, turn, f.calls.Load())
	return turn
}

func (f *omniFixture) decide(turn agentharness.AgentTurnDTO, action, value string) {
	f.t.Helper()
	if err := f.svc.ResolveRunDecision(context.Background(), turn.ID, turn.Progress.Omni.Seq, action, value); err != nil {
		f.t.Fatal(err)
	}
}

var readFirst = toolRequest{"read_selected_mail", `{"ref":"M1","offset":0}`}
var freeTime = toolRequest{"find_free_slots", `{"ref":"M1","start":"2027-01-12T14:00:00+08:00","end":"2027-01-12T18:00:00+08:00","requested":"2027-01-12T15:00:00+08:00","minutes":30}`}
var previewFirst = toolRequest{"reply_preview", `{"ref":"M1","body":"请问 15:30 或 16:30 方便吗？"}`}
