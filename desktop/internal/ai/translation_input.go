package ai

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"strings"

	"omnimail/internal/apperr"
)

type translationInput struct {
	all           []string
	batches       [][]string
	subject, hash string
	redact        bool
}

// 本地回填也走同一守卫：文件夹、邮件头或风险评级可能在上次翻译之后变化。
func prepareMailTranslation(ctx context.Context, db *sql.DB, key translationCacheKey, override bool) (translationInput, error) {
	var in translationInput
	var folder, subject, text, markup, snippet, headers, security string
	var blocked bool
	err := db.QueryRowContext(ctx, `SELECT folder,subject,body_text,body_html_sanitized,snippet,raw_headers,security_json,ai_blocked
		FROM messages WHERE id=?`, key.mailID).Scan(&folder, &subject, &text, &markup, &snippet, &headers, &security, &blocked)
	if err != nil {
		return in, apperr.New(apperr.CodeNotFound, "未找到要翻译的邮件")
	}
	cls := ClassifySensitiveMail(folder, subject, text, snippet, headers, security, blocked)
	if cls.Tier == SensitiveHard {
		return in, apperr.New(apperr.CodeAiSensitiveBlocked, cls.Reason)
	}
	segments, err := mailTranslationSegments(markup, text)
	if err != nil {
		return in, err
	}
	segCls := ClassifySensitiveMail(folder, subject, strings.Join(segments, "\n"), snippet, headers, security, blocked)
	if segCls.Tier == SensitiveHard || (segCls.Tier == SensitiveSoft && cls.Tier == SensitiveNone) {
		cls = segCls
	}
	if cls.Tier == SensitiveHard {
		return in, apperr.New(apperr.CodeAiSensitiveBlocked, cls.Reason)
	}
	in.redact = cls.Tier == SensitiveSoft
	if in.redact && !override {
		return in, apperr.New(apperr.CodeAiSensitiveSoftBlocked, cls.Reason)
	}
	h := sha256.New()
	for _, part := range []string{subject, text, markup, string(cls.Tier)} {
		fmt.Fprintf(h, "%d:%s", len(part), part)
	}
	in.hash = fmt.Sprintf("%x", h.Sum(nil)[:8])
	subject = strings.TrimSpace(subject)
	if key.includeSubject && canTranslateText(subject) {
		in.subject = subject
		in.all = append(in.all, subject)
	}
	for _, seg := range segments {
		if seg != in.subject {
			in.all = append(in.all, seg)
		}
	}
	if len(in.all) == 0 {
		return in, apperr.New(apperr.CodeInvalidInput, "此邮件没有可翻译的正文文字")
	}
	in.batches, err = batchTranslationSegmentsForProvider(in.all, key.provider)
	return in, err
}
