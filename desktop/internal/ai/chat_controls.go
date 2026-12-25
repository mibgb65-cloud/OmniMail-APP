package ai

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

// 整理记忆和生成回答分两次请求。等待整理时，用户可能已经收紧共享范围或禁止读取这封邮件。
func recheckChatSharing(ctx context.Context, sess *profilemgr.Session, req AskMailRequest, original config.AppSettings, forced bool) error {
	current := config.LoadProfileSettings(sess.ProfileDir)
	mail, err := loadGuardedMail(ctx, sess.DB, current, req.MailID, false, req.AllowSensitiveOverride)
	if err != nil {
		return err
	}
	if sharingScope(current) != sharingScope(original) || current.AiProvider != original.AiProvider ||
		current.AiBaseURL != original.AiBaseURL || current.AiModel != original.AiModel ||
		(current.AiRequireConfirmEachTime && !req.ConsentConfirmed) || (mail.forceRedactOTP && !forced) {
		return apperr.New(apperr.CodeAiConsentRequired, "AI 设置或邮件共享范围已变化，请重新提问")
	}
	return nil
}

type chatOperation struct {
	ctx  context.Context
	done chan struct{}
}

// 同封问答与清空互斥。只有已经取消的操作可以等待，等事务退出再交接，避免清空后旧回答重新写入。
func (g *Gateway) beginChatOperation(ctx context.Context, sess *profilemgr.Session, mailID string) (func(), error) {
	key := struct {
		session *profilemgr.Session
		mailID  string
	}{sess, mailID}
	op := &chatOperation{ctx: ctx, done: make(chan struct{})}
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		value, busy := g.chatOperations.LoadOrStore(key, op)
		if !busy {
			return sync.OnceFunc(func() { g.chatOperations.Delete(key); close(op.done) }), nil
		}
		previous := value.(*chatOperation)
		if previous.ctx.Err() == nil {
			return nil, apperr.New(apperr.CodeInvalidInput, "当前邮件的问答正在处理中，请稍后重试")
		}
		select {
		case <-previous.done:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-sess.Ctx.Done():
			return nil, sess.Ctx.Err()
		}
	}
}

func (g *Gateway) ClearMailChat(ctx context.Context, sess *profilemgr.Session, mailID string) error {
	return g.ClearMailChatWith(ctx, sess, mailID, nil)
}

// 原始问答与引用这些问答的智能体检查点在同一事务内失效。
func (g *Gateway) ClearMailChatWith(ctx context.Context, sess *profilemgr.Session, mailID string, revoke func(*sql.Tx, string) error) error {
	mailID = strings.TrimSpace(mailID)
	if !validChatMailID(mailID) {
		return apperr.New(apperr.CodeInvalidInput, "邮件标识无效")
	}
	release, err := g.beginChatOperation(ctx, sess, mailID)
	if err != nil {
		return err
	}
	defer release()
	tx, err := sess.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM ai_chat_archive WHERE message_id=?`, mailID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE ai_insights SET chat_turns_json='[]' WHERE message_id=?`, mailID); err != nil {
		return err
	}
	if revoke != nil {
		if err = revoke(tx, mailID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func PreviewChatMemory(ctx context.Context, sess *profilemgr.Session, mailID, question string, override bool) (ChatMemory, error) {
	if !validChatMailID(mailID) || !config.ValidAiText(question, 8000) {
		return ChatMemory{}, apperr.New(apperr.CodeInvalidInput, "邮件标识或提问无效")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	mail, err := loadGuardedMail(ctx, sess.DB, settings, mailID, false, override)
	if err != nil {
		return ChatMemory{}, err
	}
	redact := mail.forceRedactOTP || requiresPromptRedaction(settings.AiProvider, settings.AiBaseURL)
	scope := sharingScope(settings)
	memory, err := buildChatMemory(ctx, sess.DB, mailID, scope, strings.TrimSpace(question), redact)
	if err == nil && (len(memory.lastSources) > 0 || len(memory.lastMatches) > 0) {
		memory.LastRecall = memory.replaySources(ctx, sess.DB, mailID, scope, redact)
	}
	return memory, err
}

// 在同一封邮件的互斥区内检查，包括已归档和本机可见的其他共享范围。
func loadChatForRequest(ctx context.Context, sess *profilemgr.Session, req AskMailRequest, scope mailSharingScope, redact bool) (ChatMemory, error) {
	var duplicate bool
	err := sess.DB.QueryRowContext(ctx, `SELECT EXISTS(
        SELECT 1 FROM ai_insights i, json_each(i.chat_turns_json) t
        WHERE i.message_id=? AND json_extract(t.value,'$.id')=?
        UNION ALL SELECT 1 FROM ai_chat_archive WHERE message_id=? AND json_extract(turns_json,'$[0].id')=?
    )`, req.MailID, req.RequestID+"-user", req.MailID, req.RequestID+"-user").Scan(&duplicate)
	if err != nil {
		return ChatMemory{}, errors.New("无法核对本地问答记录")
	}
	if duplicate {
		return ChatMemory{}, apperr.New(apperr.CodeInvalidInput, "这次提问已经完成，请查看问答记录")
	}
	history, err := buildChatMemory(ctx, sess.DB, req.MailID, scope, req.Question, redact)
	if err != nil {
		return ChatMemory{}, errors.New("无法读取本地 AI 对话")
	}
	return history, nil
}
