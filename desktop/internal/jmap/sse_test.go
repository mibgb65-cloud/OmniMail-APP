package jmap

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEventSourceHeartbeatStateIdleAndFallback(t *testing.T) {
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/session":
			writeJSON(w, fakeSession(base, false))
		case "/events":
			q := r.URL.Query()
			if q.Get("types") != "Email,Mailbox" || q.Get("closeafter") != "no" || q.Get("ping") != "60" {
				t.Error("EventSource 模板错误", q)
			}
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			_, _ = fmt.Fprint(w, ": comment\r\n\r\nevent: ping\ndata: {}\n\nevent: state\ndata: {\"@type\":\"StateChange\",\ndata: \"changed\":{\"a\":{\"Email\":\"e3\",\"Mailbox\":\"m4\"}}}\n\n")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	base = srv.URL
	c, err := Connect(t.Context(), testConfig(base+"/session"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var beat, connected int
	var email, mailbox string
	err = c.watch(t.Context(), 80*time.Millisecond, PushCallbacks{
		Connected: func() { connected++ }, Heartbeat: func() { beat++ },
		StateChange: func(e, m string) { email, mailbox = e, m },
	})
	if !errors.Is(err, ErrPushIdle) || beat != 2 || connected != 1 || email != "e3" || mailbox != "m4" {
		t.Fatal(err, beat, connected, email, mailbox)
	}
	c.Session.EventSourceURL = base + "/unsupported"
	if err := c.WatchEventSource(t.Context(), PushCallbacks{}); !errors.Is(err, ErrPushUnsupported) {
		t.Fatal(err)
	}
}
