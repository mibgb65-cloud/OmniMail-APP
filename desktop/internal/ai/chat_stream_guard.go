package ai

import (
	"context"
	"sync"

	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

// 设置变更可以发生在模型整理历史或等下一段正文期间，此时没有分片回调。
type chatStreamGuard struct {
	gateway  *Gateway
	session  *profilemgr.Session
	ctx      context.Context
	cancel   context.CancelFunc
	req      AskMailRequest
	settings config.AppSettings
	forced   bool
	mu       sync.Mutex
	closed   bool
}

func (g *Gateway) trackChatStream(ctx context.Context, cancel context.CancelFunc, sess *profilemgr.Session, req AskMailRequest, settings config.AppSettings, forced bool) *chatStreamGuard {
	stream := &chatStreamGuard{gateway: g, session: sess, ctx: ctx, cancel: cancel, req: req, settings: settings, forced: forced}
	g.chatStreams.Store(req.RequestID, stream)
	return stream
}

func (s *chatStreamGuard) finish() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.gateway.chatStreams.Delete(s.req.RequestID)
}

func (s *chatStreamGuard) check() bool {
	s.mu.Lock()
	if s.closed || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	err := recheckChatSharing(s.ctx, s.session, s.req, s.settings, s.forced)
	if err == nil || s.ctx.Err() != nil {
		s.mu.Unlock()
		return err == nil && s.ctx.Err() == nil
	}
	s.cancel()
	s.mu.Unlock()
	s.gateway.emitAiError(s.req.RequestID, s.req.MailID, err)
	return false
}

func (*Gateway) OnSessionOpened(*profilemgr.Session)  {}
func (*Gateway) OnSessionClosing(*profilemgr.Session) {}

func (g *Gateway) OnSettingsChanged(sess *profilemgr.Session, _ config.AppSettings) {
	g.chatStreams.Range(func(_, value any) bool {
		stream := value.(*chatStreamGuard)
		if stream.session == sess {
			stream.check()
		}
		return true
	})
}
