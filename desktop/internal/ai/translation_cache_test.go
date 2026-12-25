package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

type translationFixture struct {
	s     *profilemgr.Session
	req   TranslateMailRequest
	query GetCachedMailTranslationRequest
	calls atomic.Int32
	seen  chan []string
}

func newTranslationFixture(t *testing.T, failSecond bool) *translationFixture {
	t.Helper()
	s, settings := setupMailActions(t)
	f := &translationFixture{s: s, seen: make(chan []string, 12)}
	var failed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := f.calls.Add(1)
		var msg struct{ Messages []ChatMessage }
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil || len(msg.Messages) != 1 {
			t.Error("引擎输入无效")
			return
		}
		_, body, _ := strings.Cut(msg.Messages[0].Content, "\n\n")
		var batch map[string]string
		if err := json.Unmarshal([]byte(body), &batch); err != nil {
			t.Error(err)
			return
		}
		second := batch["0"] == "Paragraph 7" || len(batch) == 1
		var parts []string
		for i, s := range batch {
			parts = append(parts, s)
			batch[i] = fmt.Sprintf("译%d：%s", call, s)
		}
		f.seen <- parts
		if failSecond && second && failed.CompareAndSwap(false, true) {
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusRequestTimeout)
			return
		}
		reply, _ := json.Marshal(batch)
		writeFreeTestResponse(w, string(reply))
	}))
	t.Cleanup(server.Close)
	settings.TranslationProvider, settings.TranslationEndpoint = config.TranslationProviderFree, server.URL
	saveActionSettings(t, s, settings)
	var lines []string
	for i := 1; i <= 15; i++ {
		lines = append(lines, fmt.Sprintf("Paragraph %d", i))
	}
	if _, err := s.DB.Exec(`UPDATE messages SET body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
		t.Fatal(err)
	}
	f.req = TranslateMailRequest{MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000008", Source: "en", Target: "zh-CN", ConsentConfirmed: true}
	f.query = GetCachedMailTranslationRequest{MailID: "mail-a", Provider: settings.TranslationProvider, Target: "zh-CN"}
	return f
}

func (f *translationFixture) reopen(t *testing.T) {
	t.Helper()
	if err := storage.CheckpointAndClose(f.s.DB); err != nil {
		t.Fatal(err)
	}
	db, err := storage.OpenProfileDB(f.s.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	f.s.DB = db
	t.Cleanup(func() { storage.CheckpointAndClose(db) })
}

func TestTranslateMail_PersistsAndHitsCache(t *testing.T) {
	f := newTranslationFixture(t, false)
	r, err := NewGateway(nil).TranslateMail(t.Context(), f.s, f.req)
	if err != nil || r.CompletedSegments != 15 || f.calls.Load() != 3 {
		t.Fatal("首次翻译未完整落盘", err)
	}
	f.reopen(t)
	g := NewGateway(nil)
	c, err := g.GetCachedMailTranslation(t.Context(), f.s, f.query)
	if err != nil || !c.Found || !c.Cached || c.Status != "complete" || c.Segments["Paragraph 1"] != r.Segments["Paragraph 1"] {
		t.Fatal("冷启动未恢复完整译文", err)
	}
	hit, err := g.TranslateMail(t.Context(), f.s, f.req)
	if err != nil || !hit.Cached || f.calls.Load() != 3 {
		t.Fatal("缓存命中不应调用引擎", err)
	}
	f.req.ForceRefresh = true
	fresh, err := g.TranslateMail(t.Context(), f.s, f.req)
	c, readErr := g.GetCachedMailTranslation(t.Context(), f.s, f.query)
	if err != nil || readErr != nil || fresh.Cached || f.calls.Load() != 6 || c.Segments["Paragraph 1"] == hit.Segments["Paragraph 1"] {
		t.Fatal("强刷没有替换检查点", err, readErr)
	}
	if _, err := f.s.DB.Exec(`UPDATE messages SET body_text='Changed' WHERE id='mail-a'`); err != nil {
		t.Fatal(err)
	}
	if c, err = g.GetCachedMailTranslation(t.Context(), f.s, f.query); err != nil || c.Found {
		t.Fatal("正文变更必须失效", err)
	}
}

func TestTranslateMail_ResumesFromFailedSegment(t *testing.T) {
	for _, stop := range []bool{false, true} {
		t.Run(fmt.Sprintf("stop=%t", stop), func(t *testing.T) {
			f := newTranslationFixture(t, !stop)
			bus := events.NewBus()
			g := NewGateway(bus)
			var frames []int
			bus.Subscribe(func(name string, payload any) {
				if name != events.MailTranslationBatch {
					return
				}
				p := payload.(events.MailTranslationBatchPayload)
				if p.TotalSegments != 15 {
					t.Error("初始总数不正确")
				}
				frames = append(frames, p.CompletedSegments)
				if stop && p.CompletedSegments == 6 {
					g.CancelRequest(f.req.RequestID)
				}
			})
			r, err := g.TranslateMail(t.Context(), f.s, f.req)
			if err != nil || r.CompletedSegments != 6 || (r.FailureMessage == "") != stop || fmt.Sprint(frames) != "[0 6]" {
				t.Fatal("断点不正确", frames, err)
			}
			// 取消时其他批次可能已经在途，只禁止重发已提交的片段。
			for len(f.seen) > 0 {
				<-f.seen
			}
			f.reopen(t)
			g = NewGateway(nil)
			c, err := g.GetCachedMailTranslation(t.Context(), f.s, f.query)
			if err != nil || !c.Found || c.Status != "partial" || c.CompletedSegments != 6 {
				t.Fatal("冷启动未恢复断点", err)
			}
			f.req.Resume = true
			r, err = g.TranslateMail(t.Context(), f.s, f.req)
			if err != nil || r.CompletedSegments != 15 || len(f.seen) != 2 {
				t.Fatal("未完成剩余九条", err)
			}
			for range 2 {
				for _, s := range <-f.seen {
					if c.Segments[s] != "" {
						t.Fatal("已完成片段被重新发送")
					}
				}
			}
			c, err = g.GetCachedMailTranslation(t.Context(), f.s, f.query)
			if err != nil || c.Status != "complete" || c.CompletedSegments != c.TotalSegments {
				t.Fatal("续翻未落盘", err)
			}
		})
	}
}
