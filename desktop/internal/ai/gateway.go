package ai

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

type Gateway struct {
	chatOperations      sync.Map
	chatStreams         sync.Map
	translating         sync.Map
	translationSlots    sync.Map
	mu                  sync.Mutex
	bus                 *events.Bus
	cancels             map[string]context.CancelFunc
	translationWatchdog time.Duration
	translationMaxCap   time.Duration
	translationWorkers  int
}

func NewGateway(bus *events.Bus) *Gateway {
	return &Gateway{
		bus:     bus,
		cancels: make(map[string]context.CancelFunc),
	}
}

func (g *Gateway) CancelRequest(requestID string) {
	g.mu.Lock()
	cancel := g.cancels[requestID]
	g.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (g *Gateway) AskMailStream(sess *profilemgr.Session, req AskMailRequest) (string, error) {
	req, err := normalizeMailAskRequest(req)
	if err != nil {
		return "", err
	}
	reqID := req.RequestID
	settings := config.LoadProfileSettings(sess.ProfileDir)
	mail, err := loadGuardedMail(sess.Ctx, sess.DB, settings, req.MailID, false, req.AllowSensitiveOverride)
	if err != nil {
		return "", err
	}
	mailCtx, err := mail.prepare(sess.Ctx, sess.DB, settings, req.ConsentConfirmed, false)
	if err != nil {
		return "", err
	}
	pCfg := resolveProviderConfig(sess, settings)
	scope := sharingScope(settings)
	// 正文快捷分析与自由问答共享流式传输，但不读写问答历史。
	redact := mail.forceRedactOTP || requiresPromptRedaction(pCfg.Provider, pCfg.BaseURL)
	ctx, cancel := context.WithTimeout(sess.Ctx, 90*time.Second)
	var history ChatMemory
	var release func()
	if !req.AnalysisOnly {
		release, err = g.beginChatOperation(ctx, sess, req.MailID)
		if err != nil {
			cancel()
			return "", err
		}
		history, err = loadChatForRequest(ctx, sess, req, scope, redact)
		if err != nil {
			cancel()
			release()
			return "", err
		}
	}
	if !g.registerCancel(reqID, cancel) {
		if release != nil {
			release()
		}
		cancel()
		return "", apperr.New(apperr.CodeInvalidInput, "AI 请求已在处理中")
	}
	stream := g.trackChatStream(ctx, cancel, sess, req, settings, mail.forceRedactOTP)
	go func() {
		defer g.finishRequest(reqID)
		defer stream.finish()
		var trace *chatTrace
		language := mailUILanguage(settings.Language)
		if release != nil {
			defer release()
			if !stream.check() {
				return
			}
			trace = history.refine(ctx, sess.DB, pCfg, scope, req, language, redact)
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		if (req.AnalysisOnly || history.needsRecall()) && !stream.check() {
			return
		}
		msgs := buildAskMessages(mailCtx, history, req.Question, redact, language, settings.AiPersonalMemory)
		full, sErr := StreamChat(ctx, pCfg, msgs, func(delta string) {
			if !stream.check() {
				return
			}
			if g.bus != nil {
				g.bus.Emit(events.AiChunk, events.AiChunkPayload{RequestID: reqID, MailID: req.MailID, Delta: delta})
			}
		})
		if errors.Is(ctx.Err(), context.Canceled) || errors.Is(sErr, context.Canceled) {
			return
		}
		if sErr != nil {
			g.emitAiError(reqID, req.MailID, sErr)
			return
		}
		if strings.TrimSpace(full) == "" {
			g.emitAiError(reqID, req.MailID, apperr.New(apperr.CodeInternal, "模型未返回文本内容"))
			return
		}
		if !stream.check() {
			return
		}
		if !req.AnalysisOnly {
			if err := saveChatExchange(ctx, sess.DB, req.MailID, pCfg.Model, reqID, req.Question, full, scope, trace); err != nil {
				if !errors.Is(err, context.Canceled) {
					g.emitAiError(reqID, req.MailID, apperr.New(apperr.CodeInternal, "无法在本地保存 AI 对话"))
				}
				return
			}
			release()
		}
		if g.bus != nil && ctx.Err() == nil {
			g.bus.Emit(events.AiDone, events.AiDonePayload{RequestID: reqID, MailID: req.MailID, FullText: full})
		}
	}()
	return reqID, nil
}

func (g *Gateway) AssistComposeStream(sess *profilemgr.Session, req ComposeAssistRequest) (string, error) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	cleanText, err := PrepareComposeContext(settings, req.Subject+"\n"+req.Body+"\n"+req.Prompt, req.ConsentConfirmed)
	if err != nil {
		return "", err
	}
	pCfg := resolveProviderConfig(sess, settings)
	switch strings.ToLower(req.Action) {
	case "draft", "polish", "shorten":
		cleanText = personalizedInput(cleanText, settings.AiPersonalMemory, "", requiresPromptRedaction(pCfg.Provider, pCfg.BaseURL))
	}
	msgs := buildComposeAssistMessages(req.Action, req.Tone, cleanText)
	reqID := newAiRequestID()
	ctx, cancel := context.WithTimeout(sess.Ctx, 75*time.Second)
	if !g.registerCancel(reqID, cancel) {
		cancel()
		return "", apperr.New(apperr.CodeInvalidInput, "AI 请求已在处理中")
	}

	go func() {
		defer g.finishRequest(reqID)
		full, sErr := StreamChat(ctx, pCfg, msgs, func(delta string) {
			if g.bus != nil {
				g.bus.Emit(events.AiChunk, events.AiChunkPayload{RequestID: reqID, Delta: delta})
			}
		})
		if sErr != nil {
			if !errors.Is(sErr, context.Canceled) {
				g.emitAiError(reqID, "", sErr)
			}
			return
		}
		if g.bus != nil {
			g.bus.Emit(events.AiDone, events.AiDonePayload{RequestID: reqID, FullText: full})
		}
	}()
	return reqID, nil
}

func (g *Gateway) emitAiError(reqID, mailID string, err error) {
	if g.bus == nil {
		return
	}
	st := "error"
	msg := apperr.MessageOf(err, "AI 服务暂时不可用，请稍后重试")
	var pe *ProviderError
	if errors.As(err, &pe) {
		st = pe.RunStatus
		msg = pe.Message
	}
	g.bus.Emit(events.AiError, events.AiErrorPayload{RequestID: reqID, MailID: mailID, RunStatus: st, Message: msg})
}
