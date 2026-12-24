package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/security"
)

type SensitiveTier string

const (
	SensitiveNone SensitiveTier = "none"
	SensitiveSoft SensitiveTier = "soft"
	SensitiveHard SensitiveTier = "hard"
)

type SensitiveClassification struct {
	Tier     SensitiveTier
	Category string
	Reason   string
}

// PrepareMailContext 执行 5 步隐私守卫校验、最小上下文裁剪与敏感字段正则脱敏。
func PrepareMailContext(ctx context.Context, db MailReader, settings config.AppSettings, mailID string, consentConfirmed, autoTriggered bool) (string, error) {
	return PrepareMailContextWithOverride(ctx, db, settings, mailID, consentConfirmed, autoTriggered, false)
}

func PrepareMailContextWithOverride(ctx context.Context, db MailReader, settings config.AppSettings, mailID string, consentConfirmed, autoTriggered, allowSensitiveOverride bool) (string, error) {
	mail, err := loadGuardedMail(ctx, db, settings, mailID, autoTriggered, allowSensitiveOverride)
	if err != nil {
		return "", err
	}
	return mail.prepare(ctx, db, settings, consentConfirmed, autoTriggered)
}

type guardedMail struct {
	mailMetadata
	subject, body, snippet string
	forceRedactOTP         bool
}

func loadGuardedMail(ctx context.Context, db MailReader, settings config.AppSettings, mailID string, autoTriggered, allowSensitiveOverride bool) (guardedMail, error) {
	if !settings.AiEnabled {
		return guardedMail{}, apperr.New(apperr.CodeAiDisabled, "AI 助手未启用，请前往“设置 → AI 助手”开启")
	}
	if autoTriggered && !settings.AiAutoSummarizeOnOpen {
		return guardedMail{}, apperr.New(apperr.CodeAiDisabled, "尚未开启阅读邮件时自动生成摘要")
	}

	var mail guardedMail
	var folder, rawHeaders, secJSON string
	var aiBlocked int
	err := db.QueryRowContext(ctx, `
		SELECT folder, subject, body_text, snippet, raw_headers, security_json, ai_blocked,
		       sender_name, sender_email, to_json, cc_json, sent_at
		FROM messages WHERE id = ?
	`, mailID).Scan(&folder, &mail.subject, &mail.body, &mail.snippet, &rawHeaders, &secJSON, &aiBlocked,
		&mail.sender.Name, &mail.sender.Email, &mail.toJSON, &mail.ccJSON, &mail.sentAt)
	if err != nil {
		if ctx.Err() != nil {
			return guardedMail{}, ctx.Err()
		}
		return guardedMail{}, apperr.New(apperr.CodeNotFound, "找不到该邮件，无法读取")
	}

	cls := ClassifySensitiveMail(folder, mail.subject, mail.body, mail.snippet, rawHeaders, secJSON, aiBlocked != 0)
	switch cls.Tier {
	case SensitiveHard:
		return guardedMail{}, apperr.New(apperr.CodeAiSensitiveBlocked, cls.Reason)
	case SensitiveSoft:
		if !allowSensitiveOverride || autoTriggered {
			return guardedMail{}, apperr.New(apperr.CodeAiSensitiveSoftBlocked, cls.Reason)
		}
		mail.forceRedactOTP = true
	}
	if settings.AiIncludePriority {
		mail.priority = priorityLabel(rawHeaders)
	}
	return mail, nil
}

func (mail guardedMail) prepare(ctx context.Context, db MailReader, settings config.AppSettings, consentConfirmed, autoTriggered bool) (string, error) {
	return mail.prepareWithLimit(ctx, db, settings, consentConfirmed, autoTriggered, 8000)
}

func (mail guardedMail) prepareWithLimit(ctx context.Context, db MailReader, settings config.AppSettings, consentConfirmed, autoTriggered bool, limit int) (string, error) {
	rawBody := strings.TrimSpace(mail.body)
	if rawBody == "" {
		rawBody = strings.TrimSpace(mail.snippet)
	}
	trimmedBody := truncateRunes(rawBody, limit)

	prepared := trimmedBody
	scopeNote := "仅邮件正文，不含附件"
	headers, err := mail.sharedHeaders(ctx, db, settings)
	if err != nil {
		return "", err
	}
	if len(headers) > 0 {
		prepared = strings.Join(headers, "\n") + "\n正文内容：\n" + trimmedBody
		scopeNote = "正文及所选邮件信息，不含附件"
	}

	if settings.AiRequireConfirmEachTime && !consentConfirmed && !autoTriggered {
		return "", apperr.New(
			apperr.CodeAiConsentRequired,
			fmt.Sprintf("即将发送约 %d 个字符的内容（%s）至 %s", len([]rune(prepared)), scopeNote, config.AiProviderName(settings.AiProvider)),
		)
	}

	if mail.forceRedactOTP {
		prepared = RedactOutgoingPrompt(RedactOTPValues(prepared))
	} else if requiresPromptRedaction(settings.AiProvider, settings.AiBaseURL) {
		prepared = RedactOutgoingPrompt(prepared)
	}
	return prepared, nil
}

func ClassifyMailAccess(folder, securityJSON string, aiBlocked bool) SensitiveClassification {
	if aiBlocked {
		return SensitiveClassification{Tier: SensitiveHard, Category: "ai_blocked", Reason: "当前邮件已被手动标记为禁止 AI 读取"}
	}
	switch strings.ToLower(strings.TrimSpace(folder)) {
	case "spam":
		return SensitiveClassification{Tier: SensitiveHard, Category: "blocked_folder", Reason: "垃圾邮件已按隐私设置禁止发送给 AI"}
	case "trash":
		return SensitiveClassification{Tier: SensitiveHard, Category: "blocked_folder", Reason: "回收站邮件已按隐私设置禁止发送给 AI"}
	}
	var warning security.SecurityWarningResult
	if securityJSON != "" && json.Unmarshal([]byte(securityJSON), &warning) == nil && strings.EqualFold(warning.Level, "danger") {
		return SensitiveClassification{Tier: SensitiveHard, Category: "phishing_danger", Reason: "本地安全检查发现较高钓鱼风险"}
	}
	return SensitiveClassification{Tier: SensitiveNone}
}

func ClassifySensitiveMail(folder, subject, body, snippet, rawHeaders, securityJSON string, aiBlocked bool) SensitiveClassification {
	if access := ClassifyMailAccess(folder, securityJSON, aiBlocked); access.Tier == SensitiveHard {
		return access
	}
	if rePrivateKeyPEM.MatchString(subject) || rePrivateKeyPEM.MatchString(body) || rePrivateKeyPEM.MatchString(snippet) {
		return SensitiveClassification{Tier: SensitiveHard, Category: "private_key", Reason: "检测到私钥内容，已阻止发送给 AI"}
	}

	isNewsletter := hasNewsletterHeaders(rawHeaders)
	content := body
	if strings.TrimSpace(content) == "" {
		content = snippet
	}
	shortBody := utf8.RuneCountInString(content) < 2500

	if reOTPLabel.MatchString(subject) && (!isNewsletter || hasStandaloneOTPCode(subject)) {
		return SensitiveClassification{Tier: SensitiveSoft, Category: "otp_code", Reason: "邮件主题可能包含一次性验证码或动态口令"}
	}
	if !isNewsletter && hasOTPCodeNearLabel(otpGuardPrefix(content), 160) {
		return SensitiveClassification{Tier: SensitiveSoft, Category: "otp_code", Reason: "邮件正文可能包含验证码"}
	}
	if !isNewsletter && shortBody {
		if rePasswordReset.MatchString(subject) {
			return SensitiveClassification{Tier: SensitiveSoft, Category: "password_reset", Reason: "邮件主题可能涉及密码重置"}
		}
		if rePasswordReset.MatchString(content) && reResetActionContext.MatchString(content) {
			return SensitiveClassification{Tier: SensitiveSoft, Category: "password_reset", Reason: "邮件正文可能包含密码重置指引或验证链接"}
		}
	}
	return SensitiveClassification{Tier: SensitiveNone}
}

func IsSensitiveMail(folder, subject, body, securityJSON string, aiBlocked bool) bool {
	return ClassifySensitiveMail(folder, subject, body, "", "", securityJSON, aiBlocked).Tier != SensitiveNone
}

func otpGuardPrefix(content string) string {
	// 长尾免责声明不能让正文开头的验证码避开摘要拦截。
	n := 2500
	for i := range content {
		if n == 0 {
			return content[:i]
		}
		n--
	}
	return content
}
