package config

import (
	"net/url"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
)

const (
	TranslationProviderFree      = "bilibili"
	TranslationProviderGoogle    = "google"
	TranslationProviderMyMemory  = "mymemory"
	TranslationProviderLibre     = "libretranslate"
	TranslationProviderAI        = "ai"
	DefaultTranslationEndpoint   = "https://api.bilibili.com/x/intl/translate/v2"
	DefaultLibreEndpoint         = "http://127.0.0.1:5000/translate"
	DefaultTranslationTimeoutSec = 8
)

func NormalizeTranslationEndpoint(value string) (string, error) {
	value = strings.TrimSpace(value)
	u, err := url.Parse(value)
	if len(value) > 2048 || err != nil || u.Hostname() == "" || u.User != nil ||
		(u.Scheme != "http" && u.Scheme != "https") || strings.ContainsAny(value, "?#\\") {
		return "", apperr.New(apperr.CodeInvalidInput, "请输入有效的 HTTP 或 HTTPS 翻译服务地址，不含账号或参数")
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return "", apperr.New(apperr.CodeInvalidInput, "翻译服务地址端口无效")
		}
	}
	u.Host = strings.ToLower(u.Host)
	return u.String(), nil
}

func validTranslationProvider(provider string) bool {
	switch provider {
	case TranslationProviderFree, TranslationProviderGoogle, TranslationProviderMyMemory, TranslationProviderLibre, TranslationProviderAI:
		return true
	}
	return false
}

func ValidateTranslationSettingsPatch(patch AppSettingsPatch) error {
	if p := patch.TranslationProvider; p != nil && !validTranslationProvider(*p) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的翻译服务商")
	}
	if secs := patch.TranslationTimeoutSec; secs != nil && !validTranslationTimeout(*secs) {
		return apperr.New(apperr.CodeInvalidInput, "翻译请求超时应为 1 至 30 秒")
	}
	for _, endpoint := range []*string{patch.TranslationEndpoint, patch.TranslationLibreEndpoint} {
		if endpoint != nil {
			if _, err := NormalizeTranslationEndpoint(*endpoint); err != nil {
				return err
			}
		}
	}
	return nil
}

func validTranslationTimeout(sec int) bool { return sec >= 1 && sec <= 30 }

func normalizeStoredTranslationSettings(s *AppSettings) {
	if !validTranslationProvider(s.TranslationProvider) {
		s.TranslationProvider = TranslationProviderFree
		s.TranslationEnabled = false
	}
	normalize := func(value, fallback, provider string) string {
		if endpoint, err := NormalizeTranslationEndpoint(value); err == nil {
			return endpoint
		}
		// 非法存量地址不能悄悄改发给另一家端点。
		if s.TranslationProvider == provider {
			s.TranslationEnabled = false
		}
		return fallback
	}
	s.TranslationEndpoint = normalize(s.TranslationEndpoint, DefaultTranslationEndpoint, TranslationProviderFree)
	s.TranslationLibreEndpoint = normalize(s.TranslationLibreEndpoint, DefaultLibreEndpoint, TranslationProviderLibre)
	if !validTranslationTimeout(s.TranslationTimeoutSec) {
		s.TranslationTimeoutSec = DefaultTranslationTimeoutSec
	}
}

func applyTranslationPatch(out *AppSettings, p AppSettingsPatch) {
	if p.TranslationEnabled != nil {
		out.TranslationEnabled = *p.TranslationEnabled
	}
	if p.TranslationProvider != nil {
		out.TranslationProvider = *p.TranslationProvider
	}
	if p.TranslationEndpoint != nil {
		if endpoint, err := NormalizeTranslationEndpoint(*p.TranslationEndpoint); err == nil {
			out.TranslationEndpoint = endpoint
		}
	}
	if p.TranslationLibreEndpoint != nil {
		if endpoint, err := NormalizeTranslationEndpoint(*p.TranslationLibreEndpoint); err == nil {
			out.TranslationLibreEndpoint = endpoint
		}
	}
	if p.TranslationTimeoutSec != nil {
		out.TranslationTimeoutSec = *p.TranslationTimeoutSec
	}
}
