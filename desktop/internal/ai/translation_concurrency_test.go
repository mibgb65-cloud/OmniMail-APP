package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/config"
)

func TestTranslateMail_PoisonPillSkipAndCircuitBreaker(t *testing.T) {
	t.Run("singlePoisonSkippedAndRetriedAlone", func(t *testing.T) {
		sess, settings := setupMailActions(t)
		settings.TranslationProvider = config.TranslationProviderFree
		const poison = "Poison segment #3"
		lines := []string{"Healthy 1", "Healthy 2", poison, "Healthy 4", "Healthy 5", "Healthy 6", "Healthy 7"}
		if _, err := sess.DB.Exec(`UPDATE messages SET subject='Topic', body_html_sanitized='', body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
			t.Fatal(err)
		}
		var blockPoison atomic.Bool
		blockPoison.Store(true)
		var retryPayloads []string
		var mu sync.Mutex
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			isBatch, segs, single := decodeFreePrompt(t, r)
			if !blockPoison.Load() {
				mu.Lock()
				if isBatch {
					for _, v := range segs {
						retryPayloads = append(retryPayloads, v)
					}
				} else {
					retryPayloads = append(retryPayloads, single)
				}
				mu.Unlock()
			}
			hasPoison := (!isBatch && single == poison)
			if isBatch {
				for _, v := range segs {
					if v == poison {
						hasPoison = true
					}
				}
			}
			if blockPoison.Load() && hasPoison {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"code":1001,"message":"内容触发安全过滤"}`)
				return
			}
			if !isBatch {
				writeFreeTestResponse(w, "译："+single)
				return
			}
			for k, v := range segs {
				segs[k] = "译：" + v
			}
			raw, _ := json.Marshal(segs)
			writeFreeTestResponse(w, string(raw))
		}))
		defer server.Close()
		settings.TranslationEndpoint = server.URL + "/translate"
		if err := config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
			t.Fatal(err)
		}
		g := NewGateway(nil)
		res, err := g.TranslateMail(t.Context(), sess, TranslateMailRequest{
			ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000201",
			Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
		})
		if err != nil || res.CompletedSegments != 7 || res.TotalSegments != 8 || res.FailedSegments != 1 ||
			res.Segments[poison] != "" || res.Segments["Healthy 7"] != "译：Healthy 7" || res.FailureMessage == "" {
			t.Fatalf("单条毒丸应隔离跳过并继续后续段落: %+v err=%v", res, err)
		}
		cached, err := g.GetCachedMailTranslation(t.Context(), sess, GetCachedMailTranslationRequest{
			ProfileID: sess.Meta.ID, MailID: "mail-a", Provider: config.TranslationProviderFree, Target: "zh-CN", IncludeSubject: true,
		})
		if err != nil || !cached.Found || cached.Status != "partial" || cached.FailedSegments != 1 {
			t.Fatalf("缓存应记录 partial 与 failedSegments=1: %+v err=%v", cached, err)
		}
		blockPoison.Store(false)
		res2, err := g.TranslateMail(t.Context(), sess, TranslateMailRequest{
			ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000202",
			Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
		})
		if err != nil || res2.CompletedSegments != 8 || res2.FailedSegments != 0 || len(retryPayloads) != 1 || retryPayloads[0] != poison {
			t.Fatalf("重试失败项应仅补翻缺失的那一条: payloads=%v res=%+v err=%v", retryPayloads, res2, err)
		}
	})

	t.Run("threeConsecutiveFailuresTripCircuitBreaker", func(t *testing.T) {
		sess, settings := setupMailActions(t)
		settings.TranslationProvider = config.TranslationProviderFree
		lines := []string{"Bad 1", "Bad 2", "Bad 3", "Healthy 4", "Healthy 5"}
		if _, err := sess.DB.Exec(`UPDATE messages SET subject='Bad 0', body_html_sanitized='', body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"code":1002,"message":"单条连续异常"}`)
		}))
		defer server.Close()
		settings.TranslationEndpoint = server.URL + "/translate"
		if err := config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
			t.Fatal(err)
		}
		_, err := NewGateway(nil).TranslateMail(t.Context(), sess, TranslateMailRequest{
			ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000203",
			Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
		})
		if err == nil || !strings.Contains(err.Error(), "连续多条片段翻译失败") {
			t.Fatalf("连续 3 条失败应触发熔断停止: %v", err)
		}
	})
}

func TestTranslateMail_BoundedConcurrencyAndRateLimitDowngrade(t *testing.T) {
	sess, settings := setupMailActions(t)
	settings.TranslationProvider = config.TranslationProviderFree
	var lines []string
	for i := range 29 {
		lines = append(lines, fmt.Sprintf("Concurrent item %d", i))
	}
	if _, err := sess.DB.Exec(`UPDATE messages SET subject='Concurrent header', body_html_sanitized='', body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
		t.Fatal(err)
	}
	var totalCalls, inFlight, maxInFlight, postDowngradeMax, rateLimitCount atomic.Int32
	var downgraded atomic.Bool
	bothEntered := make(chan struct{})
	var enteredOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := totalCalls.Add(1)
		cur := inFlight.Add(1)
		defer inFlight.Add(-1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		if downgraded.Load() {
			for {
				prev := postDowngradeMax.Load()
				if cur <= prev || postDowngradeMax.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(25 * time.Millisecond)
		}
		if call == 2 || call == 3 {
			if cur >= 2 {
				enteredOnce.Do(func() { close(bothEntered) })
			}
			select {
			case <-bothEntered:
			case <-time.After(250 * time.Millisecond):
			}
		}
		_, segs, _ := decodeFreePrompt(t, r)
		if segs["0"] == "Concurrent item 5" && rateLimitCount.Add(1) <= 2 {
			if rateLimitCount.Load() == 2 {
				downgraded.Store(true)
			}
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		for k, v := range segs {
			segs[k] = "译：" + v
		}
		raw, _ := json.Marshal(segs)
		writeFreeTestResponse(w, string(raw))
	}))
	defer server.Close()
	settings.TranslationEndpoint = server.URL + "/translate"
	if err := config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
		t.Fatal(err)
	}
	res, err := NewGateway(nil).TranslateMail(t.Context(), sess, TranslateMailRequest{
		ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000204",
		Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
	})
	if err != nil || res.CompletedSegments != 30 {
		t.Fatalf("并发调度 + 429 降级后应完成全部 30 条翻译: done=%d err=%v", res.CompletedSegments, err)
	}
	if maxInFlight.Load() < 2 || postDowngradeMax.Load() > 1 {
		t.Fatalf("应先并发（max=%d>=2）并在 429 后降级为串行（postMax=%d<=1）", maxInFlight.Load(), postDowngradeMax.Load())
	}
}
