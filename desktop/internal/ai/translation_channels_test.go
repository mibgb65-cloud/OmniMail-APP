package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"omnimail/internal/config"
)

func TestTranslationTextProtocols(t *testing.T) {
	for _, tc := range []struct {
		provider, source, response, detected string
		want                                 []string
	}{
		{"google", "auto", `[["早上好","en"],["下午好","en"]]`, "en", []string{"早上好", "下午好"}},
		{"google", "en", `["早上好","下午好"]`, "en", []string{"早上好", "下午好"}},
		{"mymemory", "auto", `{"responseData":{"translatedText":"早上好","detectedLanguage":"en-GB"},"responseStatus":200}`, "en", []string{"早上好"}},
		{"libretranslate", "auto", `{"translatedText":["早上好"],"detectedLanguage":[{"language":"zh-Hant"}]}`, "zh-TW", []string{"早上好"}},
	} {
		src, got, err := decodeTextTranslation(tc.provider, tc.source, tc.response, len(tc.want))
		if err != nil || src != tc.detected || !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s 译文解析错误: %s %v %v", tc.provider, src, got, err)
		}
		if _, _, err := decodeTextTranslation(tc.provider, tc.source, tc.response, len(tc.want)+1); err == nil {
			t.Fatal("禁止错位写入")
		}
	}
	const quota = `{"quotaFinished":true,"responseStatus":200,"responseData":{"translatedText":"private error"}}`
	if _, _, err := decodeTextTranslation("mymemory", "auto", quota, 1); err == nil || !isFatalTranslationError(err, t.Context()) || strings.Contains(err.Error(), "private") {
		t.Fatal("额度错误不得重试、保存上游信息或写入译文")
	}
	for _, provider := range []string{"google", "mymemory"} {
		post, err := buildTextPost(provider, "https://example.invalid", "auto", "zh-CN", []string{"Text & +"})
		values, parseErr := url.ParseQuery(string(post.payload))
		if err != nil || parseErr != nil || values.Get("q") != "Text & +" || strings.Contains(post.endpoint, "Text") || strings.Contains(post.endpoint, "example.invalid") {
			t.Fatal("固定渠道只能用请求体传递文字")
		}
		if provider == "mymemory" && values.Get("langpair") != "autodetect|zh-CN" {
			t.Fatal("自动识别代码错误")
		}
	}
}

func TestLibreTranslationStartsTwoBatchesTogether(t *testing.T) {
	sess, settings := setupMailActions(t)
	settings.TranslationProvider, settings.AiEnabled = "libretranslate", false
	settings.TranslationEndpoint = "https://example.invalid/unused"
	var lines []string
	for i := range 7 {
		lines = append(lines, fmt.Sprintf("Line %d test@example.org", i))
	}
	if _, err := sess.DB.Exec(`UPDATE messages SET body_text=?, body_html_sanitized='' WHERE id='mail-a'`, strings.Join(lines, "\n")); err != nil {
		t.Fatal(err)
	}
	second := make(chan struct{})
	var once sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Q                      []string
			Source, Target, Format string
		}
		if r.URL.Path != "/translate" || r.Method != "POST" || r.Header.Get("Authorization") != "" ||
			json.NewDecoder(r.Body).Decode(&req) != nil || req.Source != "auto" || req.Target != "zh" || req.Format != "text" {
			t.Error("LibreTranslate 请求格式错误")
			w.WriteHeader(400)
			return
		}
		if len(req.Q) == 6 {
			select {
			case <-second:
			case <-time.After(2 * time.Second):
				t.Error("第二批在等待第一批结束")
			}
		} else {
			once.Do(func() { close(second) })
		}
		for i, s := range req.Q {
			if !strings.Contains(s, "[REDACTED_EMAIL]") {
				t.Error("未脱敏的邮件地址")
			}
			req.Q[i] = "译" + s
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"translatedText": req.Q})
	}))
	defer server.Close()
	settings.TranslationLibreEndpoint = server.URL + "/translate"
	saveActionSettings(t, sess, settings)
	g := NewGateway(nil)
	r, err := g.TranslateMail(t.Context(), sess, TranslateMailRequest{MailID: "mail-a", ProfileID: sess.Meta.ID,
		RequestID: "00000000-0000-4000-8000-000000000331", Provider: "libretranslate", Source: "auto", Target: "zh-CN", ConsentConfirmed: true})
	if err != nil || r.CompletedSegments != 7 || r.Segments[lines[6]] != "译Line 6 [REDACTED_EMAIL]" {
		t.Fatalf("未完成并行翻译: %v", err)
	}
}

func TestMyMemoryTranslationChunks(t *testing.T) {
	text := strings.Repeat("中文😀。", 140)
	limit := segmentSplitLimit("mymemory", text)
	engine := translationEngine{provider: "mymemory", chunkWorkers: 2,
		single: func(ctx context.Context, source, target, piece string) (string, string, error) {
			if len(piece) > 500 {
				t.Error("分块超过字节上限")
			}
			return "zh-CN", piece, nil
		},
	}
	_, got, err := translateSegmentInChunks(t.Context(), engine, "auto", "en", text, limit, nil)
	if err != nil || text != got {
		t.Fatal("分块重组改变了顺序或截断了字符")
	}
}

func TestTranslationCacheScopes(t *testing.T) {
	s := config.DefaultAppSettings()
	s.TranslationProvider, s.AiProvider, s.AiBaseURL = "ai", "custom", "https://one.example/v1"
	key := translationEngineKey(s)
	s.AiBaseURL = "https://two.example/v1"
	if key == translationEngineKey(s) {
		t.Fatal("不同 AI 地址不可共用同名模型的译文")
	}
	s.TranslationProvider = "google"
	key = translationEngineKey(s)
	s.TranslationEndpoint = "https://different.example"
	if key != translationEngineKey(s) {
		t.Fatal("内置服务地址不应影响 Google 缓存")
	}
}
