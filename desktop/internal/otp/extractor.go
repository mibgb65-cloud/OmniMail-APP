package otp

import (
	"context"
	"strings"
	"time"
	"unicode"

	"omnimail/internal/config"
)

type MailOtpDTO struct {
	Code            string  `json:"code"`
	Issuer          string  `json:"issuer"`
	ExpiresMinutes  int     `json:"expiresMinutes,omitempty"`
	ExpiresAtUnixMs int64   `json:"expiresAtUnixMs,omitempty"`
	Confidence      float64 `json:"confidence"`
	Source          string  `json:"source"`
	ExtractedAtMs   int64   `json:"extractedAtMs"`
}

func (o MailOtpDTO) Valid() bool {
	return o.Code != "" && normalizeCode(o.Code) == o.Code && o.ExpiresAtUnixMs > 0 &&
		(o.Source == config.OtpEngineLocal || o.Source == config.OtpEngineClairic)
}

func Extract(ctx context.Context, cfg config.OtpSettings, token string, in ExtractInput) (*MailOtpDTO, error) {
	if !cfg.OtpExtractEnabled || ctx.Err() != nil || !ShouldAttemptExtraction(in) {
		return nil, nil
	}
	state, start := compactState(in)
	if cfg.OtpEngine == config.OtpEngineClairic && token != "" && cfg.ClairicURL() != "" {
		result, fallback, err := requestClairic(ctx, cfg.ClairicURL(), token, state, start)
		if !fallback || ctx.Err() != nil {
			if result.code == "" || ctx.Err() != nil {
				return nil, err
			}
			return makeOTP(in, result.code, config.OtpEngineClairic, result.confidence, result.minutes), nil
		}
	}
	if code := pickCandidate(state[start:]); code != "" {
		return makeOTP(in, code, config.OtpEngineLocal, 0.9, localMinutes(state[start:])), nil
	}
	return nil, nil
}

func makeOTP(in ExtractInput, code, source string, confidence float64, minutes int) *MailOtpDTO {
	validFor := minutes
	if validFor == 0 {
		validFor = 10
	}
	return &MailOtpDTO{Code: code, Issuer: issuer(in), Confidence: confidence, Source: source,
		ExpiresMinutes: minutes, ExpiresAtUnixMs: in.ReceivedAt.Add(time.Duration(validFor) * time.Minute).UnixMilli(),
		ExtractedAtMs: in.now().UnixMilli()}
}

func issuer(in ExtractInput) string {
	if name := limitRunes(strings.Join(strings.FieldsFunc(in.SenderName, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.In(r, unicode.Cf)
	}), " "), 64); name != "" {
		return name
	}
	domain := senderDomain(in.SenderEmail)
	if brand := map[string]string{"github.com": "GitHub", "google.com": "Google", "apple.com": "Apple", "cloudflare.com": "Cloudflare"}[domain]; brand != "" {
		return brand
	}
	return limitRunes(domain, 64)
}
