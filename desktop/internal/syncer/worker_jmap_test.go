package syncer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/jmap"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

func TestJMAPWorkerIngestQueueAndStateReconciliation(t *testing.T) {
	var base string
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/session" {
			fmt.Fprintf(w, `{"capabilities":{"%s":{},"%s":{}},"primaryAccounts":{"%s":"a"},
				"accounts":{"a":{"accountCapabilities":{"%s":{}}}},"apiUrl":%q}`, jmap.Core, jmap.Mail, jmap.Mail, jmap.Mail, base+"/api")
			return
		}
		var req jmap.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		var res jmap.Response
		var queryIDs []string
		for _, method := range req.MethodCalls {
			calls = append(calls, method.Name)
			var args struct {
				IDs        []string
				Position   int
				SinceState string
				Update     map[string]map[string]any
			}
			_ = json.Unmarshal(method.Args, &args)
			if method.Name == "Email/get" && args.IDs == nil {
				args.IDs = queryIDs
			}
			name, data := jmapFixtureResponse(t, method.Name, args.Position, args.IDs, args.SinceState, args.Update)
			if method.Name == "Email/query" {
				queryIDs, _ = data.(map[string]any)["ids"].([]string)
			}
			raw, _ := json.Marshal(data)
			res.MethodResponses = append(res.MethodResponses, jmap.Invocation{Name: name, Args: raw, ID: method.ID})
		}
		_ = json.NewEncoder(w).Encode(res)
	}))
	defer server.Close()
	base = server.URL
	client, err := jmap.Connect(t.Context(), jmap.Config{Email: "user@example.test", Secret: "test-token", SessionURL: base + "/session"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,
		imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at,protocol,jmap_email_state,jmap_mailbox_state)
		VALUES('acc','JMAP','JMAP','user@example.test','jmap','JMAP','token','','0','','','0','',0,'jmap','expired','m0')`); err != nil {
		t.Fatal(err)
	}
	acc := accounts.EmailAccountDTO{ID: "acc", Protocol: "jmap", OfflineWindowDays: 90}
	s := jmapSync{ctx: t.Context(), acc: acc, cli: client, w: &SyncWorker{sess: &profilemgr.Session{DB: db}},
		boxes: map[string]jmap.Mailbox{"in": {ID: "in", Role: "inbox"}}}
	for _, id := range []string{"old", "keep", "keep"} {
		if err := s.ingest(jmapFixtureEmail(id), IngestSourceInitial); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.delta.AddedIDs) != 2 {
		t.Fatal("远端 ID 去重失效")
	}
	keep := s.delta.AddedIDs[1]
	if _, err := MarkReadLocalAndQueue(db, []string{keep}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := ToggleStarLocalAndQueue(db, []string{keep}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.sync(); err != nil {
		t.Fatal(err)
	}
	var state, folder string
	var unread, star, threadStar, queued, deleted int
	if err := db.QueryRow(`SELECT jmap_email_state FROM accounts WHERE id='acc'`).Scan(&state); err != nil || state != "e1" {
		t.Fatal(state, err)
	}
	if err := db.QueryRow(`SELECT m.folder,m.is_unread,m.is_starred,t.has_star FROM messages m JOIN threads t ON t.id=m.thread_id WHERE m.id=?`,
		keep).Scan(&folder, &unread, &star, &threadStar); err != nil || folder != "archive" || unread != 0 || star != 1 || threadStar != 1 {
		t.Fatal(folder, unread, star, threadStar, err)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM imap_op_queue`).Scan(&queued)
	_ = db.QueryRow(`SELECT COUNT(*) FROM messages WHERE remote_msg_id='old'`).Scan(&deleted)
	if queued != 0 || deleted != 0 || !slices.Contains(calls, "Email/query") {
		t.Fatal("回写、删除或全量重对齐未完成", queued, deleted, calls)
	}
}

func jmapFixtureEmail(id string) jmap.Email {
	return jmap.Email{ID: id, BlobID: "blob-" + id, ThreadID: "thread-" + id,
		Subject: id, ReceivedAt: time.Now(), MailboxIDs: map[string]bool{"in": true}}
}

func jmapFixtureResponse(t *testing.T, method string, position int, ids []string, since string, updates map[string]map[string]any) (string, any) {
	t.Helper()
	switch method {
	case "Mailbox/get":
		return method, jmap.MailboxList{State: "m1", List: []jmap.Mailbox{{ID: "in", Role: "inbox"}, {ID: "ar", Role: "archive"}}}
	case "Mailbox/changes":
		return method, jmap.Changes{OldState: "m0", NewState: "m1"}
	case "Email/changes":
		if since != "expired" {
			t.Error("预期从过期游标重对齐")
		}
		return "error", map[string]string{"type": "cannotCalculateChanges"}
	case "Email/query":
		items := []string{}
		if position == 0 {
			items = []string{"new"}
		}
		return method, map[string]any{"ids": items, "position": position, "queryState": "q1"}
	case "Email/get":
		list := jmap.EmailList{State: "e1"}
		for _, id := range ids {
			if id == "old" {
				list.NotFound = append(list.NotFound, id)
			} else {
				e := jmapFixtureEmail(id)
				e.MailboxIDs = map[string]bool{"ar": true}
				e.Keywords = map[string]bool{"$seen": true, "$flagged": true}
				list.List = append(list.List, e)
			}
		}
		return method, list
	case "Email/set":
		if len(updates) != 1 || updates["keep"]["keywords/$seen"] != true || updates["keep"]["keywords/$flagged"] != true {
			t.Error("已读和星标未批量写回", updates)
		}
		return method, jmap.SetResult{Updated: map[string]any{"keep": nil}}
	default:
		t.Error("未预期的方法：", method)
		return "error", map[string]string{"type": "unknownMethod"}
	}
}
