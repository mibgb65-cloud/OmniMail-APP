package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestPreviewUsesOnlyCurrentProfileAndExactCachedAttachment(t *testing.T) {
	root := t.TempDir()
	store := &DesktopStateStore{configRoot: filepath.Join(root, "cfg"), localRoot: filepath.Join(root, "local"), installDir: filepath.Join(root, "app")}
	svc := NewDesktopService(store, LaunchIntent{})
	if _, err := svc.CompleteInitialSetup(InitialSetupInput{DataDir: filepath.Join(root, "data"), Preferences: DesktopPreferences{ThemePreference: "system", ResolvedTheme: "light", Language: "zh-CN"}}); err != nil {
		t.Fatal(err)
	}
	mgr := profilemgr.NewManager(store, events.NewBus())
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	session, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	acc, err := accounts.Create(session.DB, session.Vault, accounts.ConnectRequest{Email: "preview@example.test", Provider: "gmail", SkipProbe: true})
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := session.DB.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('t',?,'',1)`, acc.ID)
	exec(`INSERT INTO messages(id,account_id,thread_id,folder,sent_at,received_at) VALUES('m',?,'t','inbox',1,1)`, acc.ID)
	samples := map[string]string{"first": "one", "second": "two", "pdf": "%PDF-1.4\n%%EOF"}
	for id, value := range samples {
		sha, size, _, err := session.Blobs.PutAttachment(bytes.NewBufferString(value))
		if err != nil {
			t.Fatal(err)
		}
		exec(`INSERT INTO attachments(id,message_id,filename,size_bytes,content_id,status,blob_sha256) VALUES(?,'m','same.txt',?,?,'ready',?)`, id, size, "cid-"+id, sha)
	}
	handler := wrapAssetHandler(http.NotFoundHandler(), mgr)
	profile := url.QueryEscape(session.Meta.ID)
	for _, test := range []struct {
		id, profile string
		code        int
		contains    string
	}{
		{"first", profile, 200, `"text":"one"`}, {"second", profile, 200, `"text":"two"`}, {"pdf", profile, 200, samples["pdf"]},
		{"first", "other", 403, ""}, {"first", "", 403, ""}, {"cid-first", profile, 404, ""}, {"bad%2Fpath", profile, 400, ""},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, documentPreviewPath+test.id+"?profile="+test.profile, nil))
		if rec.Code != test.code || !strings.Contains(rec.Body.String(), test.contains) || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("附件 %s 返回状态 %d 或内容不匹配", test.id, rec.Code)
		}
		if test.id == "pdf" && rec.Header().Get("Content-Type") != "application/pdf" {
			t.Fatal("PDF 响应类型错误")
		}
		if test.code != 200 && rec.Body.Len() > 0 {
			t.Fatal("错误响应不应返回文件内容")
		}
	}
}
