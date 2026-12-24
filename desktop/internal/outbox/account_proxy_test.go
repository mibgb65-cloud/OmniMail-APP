package outbox

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
)

func TestDedicatedProxyFailureKeepsMessageQueued(t *testing.T) {
	sess := openTestOutboxSession(t)
	var attempts atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodConnect {
			attempts.Add(1)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer proxy.Close()
	var id string
	if err := sess.DB.QueryRow(`SELECT id FROM accounts WHERE is_default=1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	dedicated := config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "http", Address: proxy.Listener.Addr().String()}
	if err := accounts.UpdateProxy(sess.DB, id, dedicated); err != nil {
		t.Fatal(err)
	}
	sched := NewScheduler(nil, nil)
	draft, err := CreateDraft(sess.DB, config.LoadProfileSettings(sess.ProfileDir), CreateDraftRequest{
		Mode: "new", PrefillTo: []string{"receiver@example.test"}, Subject: "Proxy fixture", Body: "Local fixture",
	})
	if err != nil {
		t.Fatal(err)
	}
	job, err := sched.SendDraft(sess, SendDraftRequest{DraftID: draft.ID, BypassUndoWindow: true})
	if err != nil {
		t.Fatal(err)
	}
	sched.runQueue(sess.Ctx, sess, false)
	var state string
	var retry int
	var notBefore int64
	err = sess.DB.QueryRow(`SELECT state, retry_count, not_before_at FROM outbox_jobs WHERE id=?`, job.ID).
		Scan(&state, &retry, &notBefore)
	if err != nil || state != "failed_retry" || retry != 0 || notBefore <= time.Now().UnixMilli() || attempts.Load() != 1 {
		t.Fatalf("代理故障应保留队列且不消耗次数: %s/%d/%d (%v), 请求=%d", state, retry, notBefore, err, attempts.Load())
	}
}
