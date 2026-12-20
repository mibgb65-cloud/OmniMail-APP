package ai

import (
	"context"
	"database/sql"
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
func PrepareMailContext(ctx context.Context, db *sql.DB, settings config.AppSettings, mailID string, consentConfirmed, autoTriggered bool) (string, error) {
	return PrepareMailContextWithOverride(ctx, db, settings, mailID, consentConfirmed, autoTriggered, false)
}

func PrepareMailContextWithOverride(ctx context.Context, db *sql.DB, settings config.AppSettings, mailID string, consentConfirmed, autoTriggered, allowSensitiveOverride bool) (string, error) {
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

func loadGuardedMail(ctx context.Context, db *sql.DB, settings config.AppSettings, mailID string, autoTriggered, allowSensitiveOverride bool) (guardedMail, error) {
	if !settings.AiEnabled {
		return guardedMail{}, apperr.New(apperr.CodeAiDisabled, "AI 助手总开关未启用，请前往「设置 → AI 助手」开启")
	}
	if autoTriggered && !settings.AiAutoSummarizeOnOpen {
		return guardedMail{}, apperr.New(apperr.CodeAiDisabled, "尚未启用阅读时自动摘要")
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
		return guardedMail{}, apperr.New(apperr.CodeNotFound, "无法读取目标邮件")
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

func (mail guardedMail) prepare(ctx context.Context, db *sql.DB, settings config.AppSettings, consentConfirmed, autoTriggered bool) (string, error) {
	rawBody := strings.TrimSpace(mail.body)
	if rawBody == "" {
		rawBody = strings.TrimSpace(mail.snippet)
	}
	trimmedBody := truncateRunes(rawBody, 8000)

	prepared := trimmedBody
	scopeNote := "仅邮件正文，不含附件"
	headers, err := mail.sharedHeaders(ctx, db, settings)
	if err != nil {
		return "", err
	}
	if len(headers) > 0 {
		prepared = strings.Join(headers, "\n") + "\n正文内容:\n" + trimmedBody
		scopeNote = "正文及所选邮件信息，不含附件"
	}

	if settings.AiRequireConfirmEachTime && !consentConfirmed && !autoTriggered {
		return "", apperr.New(
			apperr.CodeAiConsentRequired,
			fmt.Sprintf("即将发送约 %d 字符内容（%s）至 %s", len([]rune(prepared)), scopeNote, settings.AiProvider),
		)
	}

	if mail.forceRedactOTP {
		prepared = RedactOutgoingPrompt(RedactOTPValues(prepared))
	} else if requiresPromptRedaction(settings.AiProvider, settings.AiBaseURL) {
		prepared = RedactOutgoingPrompt(prepared)
	}
	return prepared, nil
}

func ClassifySensitiveMail(folder, subject, body, snippet, rawHeaders, securityJSON string, aiBlocked bool) SensitiveClassification {
	if aiBlocked {
		return SensitiveClassification{Tier: SensitiveHard, Category: "ai_blocked", Reason: "当前邮件已被手动标记为禁止 AI 读取"}
	}
	switch strings.ToLower(strings.TrimSpace(folder)) {
	case "spam":
		return SensitiveClassification{Tier: SensitiveHard, Category: "blocked_folder", Reason: "邮件位于垃圾邮件箱，已按隐私策略禁止外发"}
	case "trash":
		return SensitiveClassification{Tier: SensitiveHard, Category: "blocked_folder", Reason: "邮件位于回收站，已按隐私策略禁止外发"}
	}
	var warning security.SecurityWarningResult
	if securityJSON != "" && json.Unmarshal([]byte(securityJSON), &warning) == nil && strings.EqualFold(warning.Level, "danger") {
		return SensitiveClassification{Tier: SensitiveHard, Category: "phishing_danger", Reason: "本地安全检查判定为高危钓鱼风险邮件"}
	}
	if rePrivateKeyPEM.MatchString(subject) || rePrivateKeyPEM.MatchString(body) || rePrivateKeyPEM.MatchString(snippet) {
		return SensitiveClassification{Tier: SensitiveHard, Category: "private_key", Reason: "检测到 PEM 私钥文本块，严禁外发"}
	}

	isNewsletter := hasNewsletterHeaders(rawHeaders)
	content := body
	if strings.TrimSpace(content) == "" {
		content = snippet
	}
	shortBody := utf8.RuneCountInString(content) < 2500

	if reOTPLabel.MatchString(subject) && (!isNewsletter || hasStandaloneOTPCode(subject)) {
		return SensitiveClassification{Tier: SensitiveSoft, Category: "otp_code", Reason: "主题命中一次性验证码/动态口令特征"}
	}
	if !isNewsletter && hasOTPCodeNearLabel(otpGuardPrefix(content), 160) {
		return SensitiveClassification{Tier: SensitiveSoft, Category: "otp_code", Reason: "正文检测到验证码标签及邻近独立验证码数字"}
	}
	if !isNewsletter && shortBody {
		if rePasswordReset.MatchString(subject) {
			return SensitiveClassification{Tier: SensitiveSoft, Category: "password_reset", Reason: "主题命中账号密码重置通知特征"}
		}
		if rePasswordReset.MatchString(content) && reResetActionContext.MatchString(content) {
			return SensitiveClassification{Tier: SensitiveSoft, Category: "password_reset", Reason: "正文检测到密码重置指引与验证链接特征"}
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
