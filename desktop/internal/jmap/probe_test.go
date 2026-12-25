package jmap

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omnimail/internal/apperr"
)

func TestProbeFourStagesAndMissingCapabilities(t *testing.T) {
	for _, name := range []string{"complete", "polling", "mail-only", "missing-mail"} {
		t.Run(name, func(t *testing.T) {
			var base string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/session":
					sess := fakeSession(base, name != "mail-only")
					if name == "missing-mail" {
						delete(sess.Capabilities, Mail)
					}
					writeJSON(w, sess)
				case "/api":
					writeJSON(w, Response{[]Invocation{invoke("Mailbox/get", "mailboxes", MailboxList{State: "m", List: []Mailbox{{ID: "inbox"}}})}})
				case "/events":
					if name == "polling" {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					w.Header().Set("Content-Type", "text/event-stream")
					w.WriteHeader(http.StatusOK)
					w.(http.Flusher).Flush()
				}
			}))
			defer srv.Close()
			base = srv.URL
			report := TestConnection(t.Context(), testConfig(base+"/session"))
			if name == "missing-mail" {
				if report.OK || report.ErrorCode != apperr.CodeJMAPCapabilityMissing || !report.Steps[1].OK || report.Steps[2].OK {
					t.Fatal(report)
				}
				return
			}
			if !report.OK || len(report.Steps) != 4 || report.DiscoveredMailboxes != 1 || report.CanSend != (name != "mail-only") {
				t.Fatal(report)
			}
			if name == "polling" && !strings.Contains(report.Steps[3].Detail, "定时检查") {
				t.Fatal("缺少降级提示", report.Steps[3])
			}
		})
	}
}
