package services

import (
	"encoding/json"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/otp"
	"omnimail/internal/profilemgr"
)

func AttachOtpRuntime(p *MailPipelineCoordinator, bus *events.Bus, copyText func(string) bool) {
	p.otpBus, p.otpCopy = bus, copyText
}

func (p *MailPipelineCoordinator) dispatchIncoming(sess *profilemgr.Session, accountID, mailID string, parsed *mailproto.ParsedEmail, unread bool) {
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	if !cfg.OtpExtractEnabled && (!cfg.ShowDesktopNotifications || !unread) {
		return
	}
	ev := NotifyMailEvent{ProfileID: sess.Meta.ID, MailID: mailID, AccountID: accountID, Sender: parsed.Sender.Name, Subject: parsed.Subject}
	if ev.Sender == "" {
		ev.Sender = parsed.Sender.Email
	}
	ev.SessionContext = sess.Ctx
	_ = sess.DB.QueryRowContext(sess.Ctx, `SELECT short_tag FROM accounts WHERE id=?`, accountID).Scan(&ev.AccountTag)
	candidate := false
	ordinary := func() {
		settings := config.LoadProfileSettings(sess.ProfileDir)
		if unread && settings.ShowDesktopNotifications {
			safe := ev
			if candidate && !settings.OtpShowCodeInSystemToast {
				// 云端没有确认时仍可回落普通通知，但不能借用可能含验证码的主题。
				safe.Sender, safe.Subject, safe.AccountTag = "OmniMail", "打开应用查看新邮件", ""
			}
			p.notifyIncoming(sess, safe)
		}
	}
	if !cfg.OtpExtractEnabled {
		ordinary()
		return
	}
	var received int64
	var securityJSON string
	var blocked bool
	if sess.DB.QueryRowContext(sess.Ctx, `SELECT received_at, security_json, ai_blocked FROM messages WHERE id=?`, mailID).
		Scan(&received, &securityJSON, &blocked) != nil {
		ordinary()
		return
	}
	in := otp.ExtractInput{
		Folder: "inbox", IsNew: true, IsIncremental: true, ReceivedAt: time.UnixMilli(received),
		Subject: parsed.Subject, Headers: parsed.RawHeaders, SenderName: parsed.Sender.Name, SenderEmail: parsed.Sender.Email,
		BodyText: parsed.BodyText, BodyHTML: parsed.BodyHTML,
	}
	if !otp.ShouldAttemptExtraction(in) {
		ordinary()
		return
	}
	candidate = true
	body := parsed.BodyText
	if body == "" {
		body = mailproto.StripHTMLToText(parsed.BodyHTML)
	}
	// OTP 的独立授权只针对验证码软拦截，不给高危钓鱼、私钥或手动禁用的邮件开例外。
	if ai.ClassifySensitiveMail("inbox", parsed.Subject, body, "", parsed.RawHeaders, securityJSON, blocked).Tier == ai.SensitiveHard {
		ordinary()
		return
	}
	work := func(engine config.OtpSettings, token string) {
		found, _ := otp.Extract(sess.Ctx, engine, token, in)
		if found == nil || !found.Valid() || time.Now().UnixMilli() >= found.ExpiresAtUnixMs {
			ordinary()
			return
		}
		current := config.LoadProfileSettings(sess.ProfileDir)
		if !current.OtpExtractEnabled || current.OtpEngine != cfg.OtpEngine || current.OtpTokenKey() != cfg.OtpTokenKey() {
			ordinary()
			return
		}
		data, _ := json.Marshal(found)
		res, err := sess.DB.ExecContext(sess.Ctx, `UPDATE messages SET otp_json=? WHERE id=? AND folder='inbox' AND ai_blocked=0 AND otp_json=''`, string(data), mailID)
		if err != nil {
			ordinary()
			return
		}
		if n, _ := res.RowsAffected(); n != 1 || sess.Ctx.Err() != nil {
			return
		}
		ev.Otp, ev.ShowOtpCode = found, current.OtpShowCodeInSystemToast
		ev.AutoCopied = current.OtpAutoCopyToClipboard && p.otpCopy != nil && p.otpCopy(found.Code)
		p.otpBus.Emit(events.MailOtpDetected, events.MailOtpDetectedPayload{
			OpenMailIntent: events.OpenMailIntent{ProfileID: ev.ProfileID, AccountID: ev.AccountID, MailID: ev.MailID},
			AccountTag:     ev.AccountTag, Sender: ev.Sender, Subject: ev.Subject, Otp: *found,
			AutoCopied: ev.AutoCopied, ShowInToast: ev.ShowOtpCode,
		})
		if unread && current.ShowDesktopNotifications {
			p.notifyIncoming(sess, ev)
		}
	}
	start := func(slots chan struct{}, cloud bool) bool {
		select {
		case slots <- struct{}{}:
		default:
			return false
		}
		go func() {
			defer func() { <-slots }()
			settings := config.LoadProfileSettings(sess.ProfileDir).OtpSettings
			if sess.Ctx.Err() != nil || settings != cfg.OtpSettings {
				ordinary()
				return
			}
			var token string
			if cloud {
				token = sess.OtpToken(settings)
			}
			work(settings, token)
		}()
		return true
	}
	if !start(p.otpSlots, cfg.OtpEngine == config.OtpEngineClairic) && !start(p.otpLocalSlots, false) {
		// 两组处理槽都繁忙时保留普通新邮件提醒，不让同步线程等待云服务或系统通知。
		ordinary()
	}
}

func (p *MailPipelineCoordinator) notifyIncoming(sess *profilemgr.Session, ev NotifyMailEvent) {
	p.mu.Lock()
	notify := p.onNotify
	p.mu.Unlock()
	if notify != nil && sess.Ctx.Err() == nil {
		notify(ev)
	}
}
