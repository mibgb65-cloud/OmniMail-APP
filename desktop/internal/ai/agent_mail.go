package ai

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"omnimail/internal/config"
)

// MailReader 允许同一套共享检查使用数据库连接或当前写入事务。
type MailReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// 授权绑定整封原文、回复目标、敏感级别及附带的问答。模型只接收经筛选的片段。
type AgentMail struct {
	SharedSubject            string `json:"-"`
	Account, Version, Folder string
	ReceivedAt               int64
	Sensitive                bool
}

func InspectAgentMail(ctx context.Context, db MailReader, s config.AppSettings, id string, history bool) (AgentMail, error) {
	var result AgentMail
	mail, err := loadGuardedMail(ctx, db, s, id, false, true)
	if err != nil {
		return result, err
	}
	result.Sensitive = mail.forceRedactOTP
	if s.AiIncludeSenderAndAttachments && !result.Sensitive {
		result.SharedSubject = truncateRunes(mail.subject, 1000)
	}
	headers, err := mail.sharedHeaders(ctx, db, s)
	if err != nil {
		return result, err
	}
	var identity string
	err = db.QueryRowContext(ctx, `SELECT account_id, folder, received_at, json_array(thread_id,sender_name,sender_email,raw_headers,subject,rfc_message_id,references_json) FROM messages WHERE id=?`, id).Scan(&result.Account, &result.Folder, &result.ReceivedAt, &identity)
	if err != nil {
		return result, err
	}
	hash := sha256.New()
	encoder := json.NewEncoder(hash)
	if err = encoder.Encode([]any{headers, identity, mail.body, mail.snippet, result.Sensitive}); err != nil {
		return result, err
	}
	if history {
		err = visitChatHistory(ctx, db, id, sharingScope(s), func(q AiChatTurn, a storedChatTurn) {
			_ = encoder.Encode(q)
			_ = encoder.Encode(a)
		})
		if err != nil {
			return result, err
		}
	}
	result.Version = fmt.Sprintf("%x", hash.Sum(nil))
	return result, nil
}

func AgentMailText(ctx context.Context, db *sql.DB, s config.AppSettings, id string, sensitive bool) (string, error) {
	mail, err := loadGuardedMail(ctx, db, s, id, false, sensitive)
	if err != nil {
		return "", err
	}
	const limit = 56000
	text, err := mail.prepareWithLimit(ctx, db, s, true, false, limit)
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(strings.TrimSpace(mail.body)) > limit {
		text += "\n[邮件过长，仅提供前 56000 字]"
	}
	return text, nil
}

// AgentMailExcerpt 只从允许共享的字段生成检索节选，长正文优先保留命中位置。
func AgentMailExcerpt(ctx context.Context, db *sql.DB, s config.AppSettings, id, query string) (string, error) {
	mail, err := loadGuardedMail(ctx, db, s, id, false, false)
	if err != nil {
		return "", err
	}
	headers, err := mail.sharedHeaders(ctx, db, s)
	if err != nil {
		return "", err
	}
	var prefix string
	if len(headers) > 0 {
		prefix = truncateRunes(RedactOutgoingPrompt(strings.Join(headers, "\n")), 240) + "\n正文内容：\n"
	}
	body := strings.TrimSpace(mail.body)
	if body == "" {
		body = strings.TrimSpace(mail.snippet)
	}
	terms := make(map[string]bool)
	for _, term := range strings.Fields(strings.ToLower(query)) {
		terms[term] = true
	}
	return prefix + sourceExcerpt(body, terms, 700-utf8.RuneCountInString(prefix), true), nil
}
