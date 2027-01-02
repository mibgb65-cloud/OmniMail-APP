package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"

	"omnimail/internal/config"
	"omnimail/internal/contacts"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/otp"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/rules"
	"omnimail/internal/security"
	"omnimail/internal/syncer"
)

type MailPipelineCoordinator struct {
	agentTasks    *AgentService
	mgr           *profilemgr.Manager
	sched         *outbox.Scheduler
	mu            sync.Mutex
	onNotify      func(NotifyMailEvent)
	calendarBus   *events.Bus
	otpSlots      chan struct{}
	otpLocalSlots chan struct{}
	otpBus        *events.Bus
	otpCopy       func(string) bool
}

func (p *MailPipelineCoordinator) SetCalendarBus(bus *events.Bus) {
	p.calendarBus = bus
}

func NewMailPipelineCoordinator(mgr *profilemgr.Manager, sched *outbox.Scheduler) *MailPipelineCoordinator {
	return &MailPipelineCoordinator{
		mgr:           mgr,
		sched:         sched,
		otpSlots:      make(chan struct{}, 4),
		otpLocalSlots: make(chan struct{}, 4),
	}
}

type NotifyMailEvent struct {
	FiledTo, Language                                         string
	InAppOnly                                                 bool
	ProfileID, MailID, AccountID, AccountTag, Sender, Subject string
	Otp                                                       *otp.MailOtpDTO
	ShowOtpCode, AutoCopied                                   bool
	SessionContext                                            context.Context
}

func (p *MailPipelineCoordinator) SetNotifier(fn func(NotifyMailEvent)) {
	p.mu.Lock()
	p.onNotify = fn
	p.mu.Unlock()
}

func (p *MailPipelineCoordinator) BeforeMessageInsert(
	tx *sql.Tx,
	accountID, accountEmail string,
	parsed *mailproto.ParsedEmail,
	defaultFolder string,
	source syncer.IngestSource,
) syncer.PreIngestDecision {
	var dec syncer.PreIngestDecision
	if parsed == nil {
		return dec
	}

	settings := config.DefaultAppSettings()
	if sess, err := p.mgr.ActiveSession(); err == nil {
		settings = config.LoadProfileSettings(sess.ProfileDir)
	}

	// 1. 黑名单前置拦截（最高优先级）
	blocked := false
	if defaultFolder == "inbox" && contacts.CheckAndCountBlocked(tx, parsed.Sender.Email) {
		blocked = true
		dec.OverrideFolder = "spam"
		dec.MarkRead = true
		dec.SuppressNotify = true
	}

	// 2. 本地零外网钓鱼与身份认证启发式检测
	if settings.PhishingCheckEnabled && defaultFolder != "sent" && defaultFolder != "drafts" {
		var rtEmails, attExts, attNames []string
		for _, rt := range parsed.ReplyTo {
			rtEmails = append(rtEmails, rt.Email)
		}
		for _, a := range parsed.Attachments {
			attExts = append(attExts, a.Ext)
			attNames = append(attNames, a.Filename)
		}
		if warn := security.EvaluatePhishing(security.PhishingCheckInput{
			SenderName:      parsed.Sender.Name,
			SenderEmail:     parsed.Sender.Email,
			ReplyToEmails:   rtEmails,
			RawHeaders:      parsed.RawHeaders,
			BodyHTML:        parsed.BodyHTML,
			AttachmentExts:  attExts,
			AttachmentNames: attNames,
		}); warn != nil {
			b, _ := json.Marshal(warn)
			dec.SecurityJSON = string(b)
		}
	}

	// 3. .ics 日程邀请解析与本地冲突检测
	if parsed.RawICS != "" && !blocked && defaultFolder != "spam" && defaultFolder != "trash" && defaultFolder != "drafts" {
		if inv, err := mailproto.ParseICSInvite(parsed.RawICS, parsed.ICSFilename, accountEmail, parsed.BodyText); err == nil && inv != nil {
			mailproto.CheckCalendarConflict(tx, accountID, inv)
			b, _ := json.Marshal(inv)
			dec.MeetingJSON = string(b)
		}
	}

	// 4. 本地自动化规则引擎（仅对首次同步进入收件箱且未命中黑名单的邮件生效）
	if defaultFolder == "inbox" && !blocked {
		outcome := rules.EvaluateForSource(tx, accountID, parsed, source == syncer.IngestSourceIncremental)
		if outcome.OverrideFolder != "" {
			dec.OverrideFolder = outcome.OverrideFolder
		}
		if outcome.MarkRead {
			dec.MarkRead = true
		}
		if outcome.MarkStarred {
			dec.MarkStarred = true
		}
		dec.AddLabelIDs = outcome.AddLabelIDs
		dec.HitRuleIDs = outcome.HitRuleIDs
	}
	return dec
}

func (p *MailPipelineCoordinator) AfterMessageCommit(
	db *sql.DB,
	accountID, accountEmail, msgID string,
	folders syncer.IngestFolders,
	parsed *mailproto.ParsedEmail,
	isNew, finalUnread bool,
	source syncer.IngestSource,
	suppressNotify bool,
) {
	if parsed == nil {
		return
	}
	eligible := folders.Workflow != "spam" && folders.Workflow != "trash" && folders.Workflow != "drafts"
	if isNew && parsed.RawICS != "" && eligible {
		p.commitCalendarMessage(db, accountID, accountEmail, msgID, parsed.Sender.Email, source == syncer.IngestSourceIncremental)
	}
	contacts.ExtractForAutomation(db, accountID, accountEmail, parsed, isNew && source == syncer.IngestSourceIncremental && eligible)

	if !isNew || source != syncer.IngestSourceIncremental || folders.Original != "inbox" || !eligible {
		return
	}
	sess, err := p.mgr.ActiveSession()
	if err != nil || sess.DB != db {
		return
	}
	if folders.Workflow == "inbox" {
		rules.MaybeSendAutoReply(sess, p.sched, accountID, accountEmail, parsed, folders.Workflow)
	}
	if suppressNotify {
		return
	}
	if folders.Final == "inbox" {
		p.dispatchIncoming(sess, accountID, msgID, parsed, finalUnread)
	} else if finalUnread {
		p.notifyFiled(sess, accountID, folders.Final, []string{msgID})
	}
}
