package ai

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"unicode/utf8"

	"omnimail/internal/config"
)

const (
	googleTranslateURL = "https://translate.googleapis.com/translate_a/t"
	myMemoryURL        = "https://api.mymemory.translated.net/get"
	myMemoryMaxBytes   = 500
)

func textTranslationEngine(settings config.AppSettings) (translationEngine, error) {
	provider := settings.TranslationProvider
	var libreEndpoint string
	if provider == config.TranslationProviderLibre {
		endpoint, err := config.NormalizeTranslationEndpoint(settings.TranslationLibreEndpoint)
		if err != nil {
			return translationEngine{}, err
		}
		libreEndpoint = endpoint
	}
	timeout := resolveSingleTimeout(settings.TranslationTimeoutSec, 5)
	client := providerHTTPClient(timeout)
	batch := func(ctx context.Context, source, target string, segments []string) (string, []string, error) {
		clean := make([]string, len(segments))
		for i, s := range segments {
			clean[i] = RedactOutgoingPrompt(s)
		}
		post, err := buildTextPost(provider, libreEndpoint, source, target, clean)
		if err != nil {
			return "", nil, err
		}
		var detected string
		items, err := runFreeWithFormatRetry(ctx, client, post, func(reply string) ([]string, error) {
			lang, texts, decodeErr := decodeTextTranslation(provider, source, reply, len(segments))
			detected = lang
			return texts, decodeErr
		})
		return detected, items, err
	}
	return translationEngine{
		provider: provider, singleTimeout: timeout, batch: batch,
		single: func(ctx context.Context, source, target, segment string) (string, string, error) {
			lang, items, err := batch(ctx, source, target, []string{segment})
			if err != nil {
				return "", "", err
			}
			return lang, items[0], nil
		},
	}, nil
}

func buildTextPost(provider, libreEndpoint, source, target string, texts []string) (translationPost, error) {
	post := translationPost{contentType: "application/x-www-form-urlencoded"}
	// 邮件文字只放在请求体中，避免出现在代理的 URL 日志里。
	switch provider {
	case config.TranslationProviderGoogle:
		params := url.Values{"client": {"gtx"}, "sl": {source}, "tl": {target}}
		post.endpoint = googleTranslateURL + "?" + params.Encode()
		post.payload = []byte(url.Values{"q": texts}.Encode())
	case config.TranslationProviderMyMemory:
		if len(texts) != 1 || len(texts[0]) > myMemoryMaxBytes {
			return post, markTruncated(translationServiceFailure("翻译片段超过 500 字节"))
		}
		if source == "auto" {
			source = "autodetect"
		}
		post.endpoint = myMemoryURL
		post.payload = []byte(url.Values{"q": texts, "langpair": {source + "|" + target}}.Encode())
	case config.TranslationProviderLibre:
		post.endpoint = libreEndpoint
		post.contentType = "application/json"
		post.payload, _ = json.Marshal(map[string]any{
			"q": texts, "format": "text", "source": libreLanguage(source), "target": libreLanguage(target),
		})
	default:
		return post, markFatalEngine(translationServiceFailure("不支持的翻译服务"))
	}
	return post, nil
}

func libreLanguage(code string) string {
	switch code {
	case "zh-CN":
		return "zh"
	case "zh-TW":
		return "zt"
	}
	return code
}

func detectedLanguage(code string) string {
	switch strings.ToLower(code) {
	case "zh", "zh-cn", "zh-hans":
		return "zh-CN"
	case "zt", "zh-tw", "zh-hant":
		return "zh-TW"
	}
	base, _, _ := strings.Cut(strings.ToLower(code), "-")
	if translationLanguages[base] != "" {
		return base
	}
	return "auto"
}

func decodeTextTranslation(provider, source, raw string, count int) (string, []string, error) {
	invalid := markSplittable(translationServiceFailure("翻译服务返回的片段不完整"))
	if count < 1 || len(raw) > maxBatchJSONBytes || !utf8.ValidString(raw) {
		return "", nil, invalid
	}
	var texts []string
	var detected string
	switch provider {
	case config.TranslationProviderGoogle:
		if source == "auto" {
			var pairs [][]string
			if json.Unmarshal([]byte(raw), &pairs) != nil || len(pairs) != count {
				return "", nil, invalid
			}
			for _, pair := range pairs {
				if len(pair) != 2 {
					return "", nil, invalid
				}
				texts = append(texts, pair[0])
			}
			detected = pairs[0][1]
		} else if json.Unmarshal([]byte(raw), &texts) != nil {
			return "", nil, invalid
		}
	case config.TranslationProviderMyMemory:
		var result struct {
			ResponseData   struct{ TranslatedText, DetectedLanguage string }
			ResponseStatus int
			QuotaFinished  bool
		}
		if json.Unmarshal([]byte(raw), &result) != nil {
			return "", nil, invalid
		}
		if result.QuotaFinished || result.ResponseStatus == 429 {
			return "", nil, markFatalEngine(translationServiceFailure("MyMemory 免费额度已用完，请稍后重试"))
		}
		if result.ResponseStatus != 200 {
			return "", nil, markFatalEngine(translationServiceFailure("MyMemory 未能翻译，请检查语言设置"))
		}
		texts, detected = []string{result.ResponseData.TranslatedText}, result.ResponseData.DetectedLanguage
	case config.TranslationProviderLibre:
		var result struct {
			TranslatedText   []string
			DetectedLanguage []struct{ Language string }
		}
		if json.Unmarshal([]byte(raw), &result) != nil {
			return "", nil, invalid
		}
		texts = result.TranslatedText
		if len(result.DetectedLanguage) > 0 {
			detected = result.DetectedLanguage[0].Language
		}
	}
	if len(texts) != count {
		return "", nil, invalid
	}
	for i, text := range texts {
		texts[i] = strings.TrimSpace(text)
		if texts[i] == "" || len(text) > maxSingleSegmentBytes {
			return "", nil, invalid
		}
	}
	if source == "auto" {
		source = detectedLanguage(detected)
	}
	return source, texts, nil
}
