package outbox

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

type TransportFunc func(ctx context.Context, cfg mailproto.EndpointConfig, from string, rcpts []string, raw []byte) error

// Scheduler 管理持久化发件队列（撤销发送窗口、定时发送、断网退避重发与 Sent 同步）。
type Scheduler struct {
	mu                sync.Mutex
	lifecycleMu       sync.Mutex
	sess              *profilemgr.Session
	tm                *oauth.TokenManager
	bus               *events.Bus
	loopCancel        context.CancelFunc
	loopDone          chan struct{}
	wakeCh            chan struct{}
	transportOverride TransportFunc
	onMessageSent     func(db *sql.DB, accountID string, to, cc []mailproto.EmailAddress)
}

func NewScheduler(tm *oauth.TokenManager, bus *events.Bus) *Scheduler {
	if tm == nil {
		tm = oauth.NewTokenManager()
	}
	return &Scheduler{tm: tm, bus: bus, wakeCh: make(chan struct{}, 1)}
}

func (s *Scheduler) SetTransportOverride(fn TransportFunc) {
	s.mu.Lock()
	s.transportOverride = fn
	s.mu.Unlock()
}

func (s *Scheduler) SetSentHook(fn func(db *sql.DB, accountID string, to, cc []mailproto.EmailAddress)) {
	s.mu.Lock()
	s.onMessageSent = fn
	s.mu.Unlock()
}

func (s *Scheduler) OnSessionOpened(sess *profilemgr.Session) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if sess == nil || sess.Ctx == nil || sess.Ctx.Err() != nil || sess == s.sess {
		return
	}
	s.stopQueue()
	if sess.Ctx.Err() != nil {
		return
	}
	s.sess = sess
	ctx, cancel := context.WithCancel(sess.Ctx)
	done := make(chan struct{})
	s.loopCancel, s.loopDone = cancel, done
	go func() {
		defer close(done)
		s.runQueue(ctx, sess, true)
	}()
}

func (s *Scheduler) OnSessionClosing(sess *profilemgr.Session) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.sess == sess {
		s.stopQueue()
	}
}

func (s *Scheduler) stopQueue() {
	if s.loopCancel != nil {
		s.loopCancel()
		<-s.loopDone
		s.loopCancel, s.loopDone, s.sess = nil, nil, nil
	}
}

func (s *Scheduler) OnSettingsChanged(sess *profilemgr.Session, _ config.AppSettings) {
	if sess != nil {
		s.WakeAccount(sess.DB, "")
	}
}

// SendDraft 校验身份锁与收件人有效性、构建 RFC5322 MIME 落盘 CAS，并进入 undo_pending 或 scheduled 状态。
func (s *Scheduler) SendDraft(sess *profilemgr.Session, req SendDraftRequest) (OutboxJobDTO, error) {
	return s.sendDraft(sess, req, nil)
}

func (s *Scheduler) sendDraft(sess *profilemgr.Session, req SendDraftRequest, guard *approvedDraft) (OutboxJobDTO, error) {
	if req.ProfileID != "" && req.ProfileID != sess.Meta.ID {
		return OutboxJobDTO{}, errApprovalChanged
	}
	draft, err := prepareDraftForSend(sess, req)
	if err != nil {
		return OutboxJobDTO{}, err
	}

	acc, err := accounts.GetByID(sess.DB, sess.Vault, draft.AccountID)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	if guard != nil && (!guard.matches(draft) || guard.from != acc.Email) {
		return OutboxJobDTO{}, errApprovalChanged
	}
	inReplyTo, refs := resolveReplyHeaders(sess.DB, draft.ReplyToMailID)
	var outAtts []mailproto.OutgoingAttachment
	for _, a := range draft.Attachments {
		outAtts = append(outAtts, mailproto.OutgoingAttachment{
			Filename: a.Name,
			MimeType: a.MimeType,
			FilePath: a.FilePath,
		})
	}
	senderName := strings.TrimSpace(acc.SenderName)
	if senderName == "" {
		senderName = acc.Name
	}
	inline, err := LoadDraftInlineImages(sess, draft.BodyHTML)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	input := mailproto.BuildMessageInput{
		FromName: senderName, FromEmail: acc.Email, ReplyTo: acc.ReplyTo,
		To: draft.To, Cc: draft.Cc, Bcc: draft.Bcc,
		Subject: draft.Subject, BodyText: draft.Body, BodyHTML: draft.BodyHTML,
		InReplyTo: inReplyTo, References: refs,
		Attachments: outAtts, InlineImages: inline,
	}
	invite, err := prepareDraftCalendar(draft, &input)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	undoSec := max(0, settings.UndoSendSeconds, req.MinUndoSeconds)
	if req.BypassUndoWindow {
		undoSec = 0
	}
	return s.persistJob(sess, draft.AccountID, &draft, input, req.ScheduledAtUnixMs, undoSec, invite, nil, guard, req.CheckVersion)
}

func resolveReplyHeaders(db *sql.DB, origMailID string) (string, []string) {
	if strings.TrimSpace(origMailID) == "" {
		return "", nil
	}
	var rfcID, refsJSON string
	if db.QueryRow(`SELECT rfc_message_id, references_json FROM messages WHERE id = ?`, origMailID).Scan(&rfcID, &refsJSON) != nil {
		return "", nil
	}
	var refs []string
	_ = json.Unmarshal([]byte(refsJSON), &refs)
	if rfcID != "" {
		refs = append(refs, rfcID)
	}
	return rfcID, refs
}

func newRandomJobID(prefix string) string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%d-%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(b))
}
