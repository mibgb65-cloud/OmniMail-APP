package jmap

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"omnimail/internal/apperr"
)

func fakeSession(base string, submit bool) Session {
	caps := func(names ...string) map[string]json.RawMessage {
		m := make(map[string]json.RawMessage)
		for _, s := range names {
			m[s] = json.RawMessage(`{}`)
		}
		return m
	}
	data := Session{
		Capabilities: caps(Core, Mail), PrimaryAccounts: map[string]string{Mail: "a"},
		Accounts: map[string]Account{"a": {AccountCapabilities: caps(Mail)}},
		APIURL:   base + "/api", UploadURL: base + "/upload/{accountId}",
		DownloadURL:    base + "/download/{accountId}/{blobId}/{name}?type={type}",
		EventSourceURL: base + "/events?types={types}&closeafter={closeafter}&ping={ping}",
	}
	if submit {
		data.Capabilities[Submission] = json.RawMessage(`{}`)
		data.PrimaryAccounts[Submission] = "a"
		data.Accounts["a"].AccountCapabilities[Submission] = json.RawMessage(`{}`)
	}
	return data
}

func testConfig(endpoint string) Config {
	return Config{Email: "user@example.test", Secret: "test-token", SessionURL: endpoint}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func decodeCalls(t *testing.T, r *http.Request) []Invocation {
	t.Helper()
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Error(err)
	}
	return req.MethodCalls
}

func TestDiscoveryAndAuth(t *testing.T) {
	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/jmap", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("发现请求不应发送凭据")
		}
		http.Redirect(w, r, "/session", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/session", func(w http.ResponseWriter, r *http.Request) {
		user, pass, basic := r.BasicAuth()
		if r.Header.Get("Authorization") == "Bearer test-token" || (basic && user == "user@example.test" && pass == "test-token") {
			writeJSON(w, fakeSession(base, true))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	base = srv.URL
	ctx := context.Background()
	endpoint, err := discoverWellKnown(ctx, srv.Client(), base+"/.well-known/jmap")
	if endpoint != base+"/session" || err != nil {
		t.Fatal(endpoint, err)
	}
	for _, mode := range []string{"token", "basic"} {
		cfg := testConfig(endpoint)
		cfg.AuthMode = mode
		c, err := Connect(ctx, cfg)
		if err != nil || c.AccountID() != "a" {
			t.Fatal(mode, err)
		}
		c.Close()
	}
	cfg := testConfig(endpoint)
	cfg.Secret = "wrong-secret"
	if _, err := Connect(ctx, cfg); apperr.CodeOf(err) != apperr.CodeAuthExpired || strings.Contains(err.Error(), cfg.Secret) {
		t.Fatal("应返回已脱敏的鉴权错误", err)
	}
	got, err := DiscoverSessionURL(ctx, srv.Client(), "alice@fastmail.fm", "")
	if err != nil || got != "https://api.fastmail.com/jmap/session" {
		t.Fatal(got, err)
	}
}

func TestEmailChangesAndExpiredState(t *testing.T) {
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/session" {
			writeJSON(w, fakeSession(base, true))
			return
		}
		var replies []Invocation
		for _, call := range decodeCalls(t, r) {
			switch call.Name {
			case "Mailbox/changes":
				replies = append(replies, invoke(call.Name, call.ID, Changes{OldState: "m0", NewState: "m1"}))
			case "Email/changes":
				if strings.Contains(string(call.Args), "expired") {
					replies = append(replies, invoke("error", call.ID, map[string]string{"type": "cannotCalculateChanges"}))
					continue
				}
				replies = append(replies, invoke(call.Name, call.ID, Changes{
					OldState: "e0", NewState: "e1", Created: []string{"a"}, Updated: []string{"b"}, Destroyed: []string{"c"},
				}))
			case "Email/get":
				var args struct{ IDs []string }
				_ = json.Unmarshal(call.Args, &args)
				replies = append(replies, invoke(call.Name, call.ID, EmailList{State: "e1", List: []Email{{ID: args.IDs[0]}}}))
			}
		}
		writeJSON(w, Response{replies})
	}))
	defer srv.Close()
	base = srv.URL
	c, err := Connect(t.Context(), testConfig(base+"/session"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	page, err := c.ChangesAndSync(t.Context(), "e0", "m0")
	if err != nil || page.Created.List[0].ID != "a" || page.Updated.List[0].ID != "b" || !reflect.DeepEqual(page.Email.Destroyed, []string{"c"}) {
		t.Fatal(page, err)
	}
	if _, err := c.ChangesAndSync(t.Context(), "expired", "m0"); apperr.CodeOf(err) != apperr.CodeJMAPStateExpired {
		t.Fatal(err)
	}
}

func TestDownloadBlobEscapesTemplateAndStreams(t *testing.T) {
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/session" {
			writeJSON(w, fakeSession(base, true))
			return
		}
		if r.URL.EscapedPath() != "/download/a/blob/a%2Fb%20%26%20%3F.txt" || r.URL.Query().Get("type") != "text/plain" {
			t.Error(r.URL.String())
		}
		_, _ = w.Write([]byte("test attachment"))
	}))
	defer srv.Close()
	base = srv.URL
	c, err := Connect(t.Context(), testConfig(base+"/session"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	r, n, err := c.DownloadBlob(t.Context(), "a", "blob", "a/b & ?.txt", "text/plain")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	body, err := io.ReadAll(r)
	if n != int64(len(body)) || string(body) != "test attachment" || err != nil {
		t.Fatal(n, string(body), err)
	}
}
