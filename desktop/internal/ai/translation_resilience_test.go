package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"omnimail/internal/config"
)

func decodeFreePrompt(t *testing.T, r *http.Request) (isBatch bool, batch map[string]string, single string) {
	t.Helper()
	var input struct {
		Messages []ChatMessage `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || len(input.Messages) != 1 {
		t.Fatalf("无效免费翻译请求载荷: %v", err)
	}
	head, body, ok := strings.Cut(input.Messages[0].Content, "\n\n")
	if !ok {
		t.Fatalf("缺少双换行分隔的提示头: %q", input.Messages[0].Content)
	}
	if strings.Contains(head, "JSON 对象") {
		if err := json.Unmarshal([]byte(body), &batch); err != nil {
			t.Fatalf("批量 JSON 解析失败: %v", err)
		}
		return true, batch, ""
	}
	return false, nil, body
}

func TestTranslateMail_WatchdogExtendsOnProgressAndStopsWhenStalled(t *testing.T) {
	t.Run("progressResetsWatchdog", func(t *testing.T) {
		sess, settings := setupMailActions(t)
		settings.TranslationProvider = config.TranslationProviderFree
		var lines []string
		for i := range 14 {
			lines = append(lines, fmt.Sprintf("Newsletter item %d", i))
		}
		if _, err := sess.DB.Exec(`UPDATE messages SET subject='Daily Digest', body_html_sanitized='', body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(70 * time.Millisecond)
			_, segs, _ := decodeFreePrompt(t, r)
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
		g.translationWatchdog = 140 * time.Millisecond
		res, err := g.TranslateMail(t.Context(), sess, TranslateMailRequest{
			ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000101",
			Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
		})
		if err != nil || res.CompletedSegments != 15 {
			t.Fatalf("持续推进的批次应重置看门狗并全部完成: got=%d err=%v", res.CompletedSegments, err)
		}
	})

	t.Run("stalledTriggersWatchdogAndSavesProgress", func(t *testing.T) {
		sess, settings := setupMailActions(t)
		settings.TranslationProvider = config.TranslationProviderFree
		var lines []string
		for i := range 9 {
			lines = append(lines, fmt.Sprintf("Briefing line %d", i))
		}
		if _, err := sess.DB.Exec(`UPDATE messages SET subject='Briefing', body_html_sanitized='', body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
			t.Fatal(err)
		}
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) >= 2 {
				select {
				case <-time.After(400 * time.Millisecond):
				case <-r.Context().Done():
					return
				}
			}
			_, segs, _ := decodeFreePrompt(t, r)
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
		g.translationWatchdog = 110 * time.Millisecond
		res, err := g.TranslateMail(t.Context(), sess, TranslateMailRequest{
			ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000102",
			Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
		})
		if err != nil || res.CompletedSegments != 6 || !strings.Contains(res.FailureMessage, "长时间无进展") {
			t.Fatalf("无进展超时应返回已保存的首批进度并给出明确提示: done=%d msg=%q err=%v", res.CompletedSegments, res.FailureMessage, err)
		}
	})
}

func TestTranslateMail_BinarySplitAndPlainSingleFallback(t *testing.T) {
	sess, settings := setupMailActions(t)
	settings.TranslationProvider = config.TranslationProviderFree
	const poison = "Quote \"breaker\" segment #4"
	lines := []string{"Item one", "Item two", poison, "Item five", "Item six"}
	if _, err := sess.DB.Exec(`UPDATE messages SET subject='Digest', body_html_sanitized='', body_text=? WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
		t.Fatal(err)
	}
	var plainCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isBatch, segs, single := decodeFreePrompt(t, r)
		if !isBatch {
			plainCalls.Add(1)
			writeFreeTestResponse(w, "```text\n单条译："+single+"\n```")
			return
		}
		for _, v := range segs {
			if v == poison {
				writeFreeTestResponse(w, `抱歉，这段包含未转义引号导致坏 JSON：{"0":"译"`)
				return
			}
		}
		for k, v := range segs {
			segs[k] = "批译：" + v
		}
		raw, _ := json.Marshal(segs)
		writeFreeTestResponse(w, "以下是翻译结果：\n```json\n"+string(raw)+"\n```\n已完成。")
	}))
	defer server.Close()
	settings.TranslationEndpoint = server.URL + "/translate"
	if err := config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
		t.Fatal(err)
	}
	res, err := NewGateway(nil).TranslateMail(t.Context(), sess, TranslateMailRequest{
		ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000103",
		Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
	})
	if err != nil || res.CompletedSegments != 6 || res.FailedSegments != 0 || plainCalls.Load() != 1 ||
		res.Segments[poison] != "单条译："+poison || res.Segments["Item one"] != "批译：Item one" {
		t.Fatalf("二分拆批 + 单条纯文本降级失败: done=%d plain=%d got=%q err=%v", res.CompletedSegments, plainCalls.Load(), res.Segments[poison], err)
	}
}

func TestTranslateMail_LongSegmentSubSplitAndLengthTruncation(t *testing.T) {
	sess, settings := setupMailActions(t)
	settings.TranslationProvider = config.TranslationProviderFree
	longMulti := strings.Repeat("Alpha beta gamma delta. ", 36) // > 850 runes，多句段落
	longClause := strings.Repeat("Clause segment words, ", 40)  // > 850 runes，单句逗号长段
	mediumTrunc := strings.Repeat("Medium sentence token ", 13) // ~286 runes，模拟触发 finish_reason=length
	body := strings.Join([]string{longMulti, longClause, mediumTrunc}, "\n\n")
	if _, err := sess.DB.Exec(`UPDATE messages SET subject='Long article', body_html_sanitized='', body_text=? WHERE id='mail-a'`, body); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isBatch, segs, single := decodeFreePrompt(t, r)
		if isBatch {
			for k, v := range segs {
				if utf8.RuneCountInString(v) > 220 {
					w.Header().Set("Content-Type", "application/json")
					_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":"{\"0\":\"半截"},"finish_reason":"length"}]}`)
					return
				}
				segs[k] = "译：" + v
			}
			raw, _ := json.Marshal(segs)
			writeFreeTestResponse(w, string(raw))
			return
		}
		if utf8.RuneCountInString(single) > 700 || (strings.Contains(single, "Medium sentence") && utf8.RuneCountInString(single) > 220) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":"半截译文"},"finish_reason":"length"}]}`)
			return
		}
		writeFreeTestResponse(w, "[块译]"+single)
	}))
	defer server.Close()
	settings.TranslationEndpoint = server.URL + "/translate"
	if err := config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
		t.Fatal(err)
	}
	res, err := NewGateway(nil).TranslateMail(t.Context(), sess, TranslateMailRequest{
		ProfileID: sess.Meta.ID, MailID: "mail-a", RequestID: "00000000-0000-4000-8000-000000000104",
		Source: "auto", Target: "zh-CN", IncludeSubject: true, ConsentConfirmed: true,
	})
	if err != nil || res.CompletedSegments != 4 ||
		!strings.Contains(res.Segments[strings.TrimSpace(longMulti)], "[块译]") ||
		!strings.Contains(res.Segments[strings.TrimSpace(longClause)], "[块译]") ||
		!strings.Contains(res.Segments[strings.TrimSpace(mediumTrunc)], "[块译]") {
		t.Fatalf("超长段与截断段子切分回拼失败: done=%d err=%v", res.CompletedSegments, err)
	}
}
