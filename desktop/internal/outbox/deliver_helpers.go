package outbox

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

var (
	reSMTP5xx  = regexp.MustCompile(`\b5[0-9]{2}\b`)
	backoffDur = []time.Duration{
		30 * time.Second,
		2 * time.Minute,
		5 * time.Minute,
		15 * time.Minute,
		30 * time.Minute,
	}
)

func (s *Scheduler) markJobFailed(db *sql.DB, job dueJobRow, permanent bool, errMsg string, durMs int64, waitForProxy bool) {
	nowMs := time.Now().UnixMilli()
	nextRetry := job.retryCount + 1
	nextState := "failed_retry"
	notBefore := nowMs
	maxR := job.maxRetries
	if maxR <= 0 {
		maxR = 5
	}
	if waitForProxy {
		// 代理故障发生在投递前，不消耗重试预算，也不阻塞其它账户的队列。
		nextRetry = job.retryCount
		notBefore = nowMs + (2 * time.Minute).Milliseconds()
	} else if permanent || nextRetry >= maxR {
		nextState = "failed"
	} else {
		idx := job.retryCount
		if idx < 0 {
			idx = 0
		}
		if idx >= len(backoffDur) {
			idx = len(backoffDur) - 1
		}
		notBefore = nowMs + backoffDur[idx].Milliseconds()
	}

	_, _ = db.Exec(`
		UPDATE outbox_jobs SET state=?, retry_count=?, not_before_at=?, last_error=?, updated_at=?
		WHERE id=?
	`, nextState, nextRetry, notBefore, errMsg, nowMs, job.id)
	_, _ = db.Exec(`
		UPDATE messages SET folder='outbox', scheduled_at=0, outbox_error=? WHERE id=?
	`, errMsg, job.msgID)
	recordSendLog(db, job.accountID, "ERROR", "邮件发送失败", errMsg, durMs)
	s.emitOutboxAndDelta(db, job.accountID, job.id, nextState, notBefore, errMsg)
}

func isPermanentSendError(err error) bool {
	if err == nil {
		return false
	}
	switch apperr.CodeOf(err) {
	case apperr.CodeProxyUnreachable:
		return false
	case apperr.CodeDeliveryUnconfirmed, apperr.CodeReceiveOnly, apperr.CodeInvalidInput, apperr.CodeNotFound, apperr.CodeAuthExpired, apperr.CodeJMAPCapabilityMissing:
		return true
	}
	low := strings.ToLower(err.Error())
	if strings.Contains(low, "err_proxy_unreachable") {
		return false
	}
	if strings.Contains(low, "err_auth_expired") || strings.Contains(low, "authentication failed") || strings.Contains(low, "invalid credentials") {
		return true
	}
	return reSMTP5xx.MatchString(err.Error())
}

func humanizeSendError(raw string) string {
	low := strings.ToLower(raw)
	switch {
	case strings.Contains(low, "http 407"):
		return "代理身份验证失败，请检查代理账号和密码"
	case strings.Contains(low, "err_proxy_unreachable"), strings.Contains(low, "代理"):
		return "代理无法连接，请检查代理地址、端口和节点"
	case strings.Contains(low, "550"):
		return "收件人地址被服务器拒绝，请核对地址后重试"
	case strings.Contains(low, "552"):
		return "邮件或附件大小超出对方服务器限制，请减少附件后重试"
	case strings.Contains(low, "5.7.139") || strings.Contains(low, "smtpclientauthentication"):
		return "Microsoft 365 组织已禁用客户端发件，请联系管理员开启或重新授权"
	case strings.Contains(low, "535") || strings.Contains(low, "auth"):
		return "发件登录失败，请检查授权码或重新完成浏览器授权"
	case strings.Contains(low, "dial") || strings.Contains(low, "timeout") || strings.Contains(low, "no such host"):
		return "当前网络不可达或连接超时，恢复联网后将自动重发"
	default:
		return "邮件发送失败，请检查网络、代理或发件设置后重试"
	}
}

func (s *Scheduler) WakeAccount(db *sql.DB, accountID string) {
	if s == nil || db == nil {
		return
	}
	nowMs := time.Now().UnixMilli()
	_, _ = db.Exec(`UPDATE outbox_jobs SET not_before_at=? WHERE state='failed_retry' AND (account_id=? OR ?='') AND not_before_at>?`,
		nowMs, accountID, accountID, nowMs)
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func appendToRemoteSent(parentCtx context.Context, db *sql.DB, ep mailproto.EndpointConfig, raw mimePayload) {
	ctx, cancel := context.WithTimeout(parentCtx, 25*time.Second)
	defer cancel()

	var remoteSent string
	_ = db.QueryRowContext(ctx, `
		SELECT mb.remote_name FROM remote_mailboxes mb
		JOIN accounts a ON a.id = mb.account_id
		WHERE LOWER(a.email) = LOWER(?) AND mb.local_folder = 'sent' LIMIT 1
	`, ep.Email).Scan(&remoteSent)
	if remoteSent == "" {
		remoteSent = "Sent Messages"
	}

	client, err := mailproto.ConnectIMAP(ctx, ep, nil)
	if err != nil {
		return
	}
	defer client.Close()
	defer context.AfterFunc(ctx, func() { _ = client.Close() })()

	cmd := client.Append(remoteSent, raw.size, &imap.AppendOptions{
		Flags: []imap.Flag{imap.FlagSeen},
		Time:  time.Now(),
	})
	if err := raw.copyTo(cmd, nil); err != nil {
		return
	}
	if err := cmd.Close(); err != nil {
		return
	}
	_, _ = cmd.Wait()
}

func recordSendLog(db *sql.DB, accountID, level, stage, detail string, durMs int64) {
	_, _ = db.Exec(`
		INSERT INTO sync_logs(account_id, protocol, level, stage, duration_ms, message, detail, created_at)
		VALUES (?, 'SMTP', ?, ?, ?, ?, ?, ?)
	`, accountID, level, stage, durMs, stage, security.RedactSensitive(detail), time.Now().UnixMilli())
}

func sendViaSMTP(ctx context.Context, ep mailproto.EndpointConfig, from string, rcpts []string, raw mimePayload, progress *sendProgress) error {
	c, err := mailproto.ConnectSMTP(ctx, ep)
	if err != nil {
		return err
	}
	defer c.Close()
	defer context.AfterFunc(ctx, func() { _ = c.Close() })()
	return submitSMTPMessage(c, from, rcpts, raw, progress,
		apperr.New(apperr.CodeDeliveryUnconfirmed, "发件结果未确认，请先检查已发送文件夹"))
}

// 发件状态和已发送副本同时可见，防止刚投递成功时读取到发件箱里的旧状态。
func markDelivered(db *sql.DB, job dueJobRow, now int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`UPDATE outbox_jobs SET state='sent',last_error='',updated_at=? WHERE id=?`, now, job.id); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE messages SET folder='sent',scheduled_at=0,outbox_error='',sent_at=?,received_at=?,is_unread=0 WHERE id=?`, now, now, job.msgID); err != nil {
		return err
	}
	return tx.Commit()
}
