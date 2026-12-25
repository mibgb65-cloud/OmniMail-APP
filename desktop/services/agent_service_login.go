package services

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"runtime"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
)

type activeLoginEntry struct {
	engine string
	handle agentharness.LoginHandle
}

func (s *AgentService) StartEngineLogin(ctx context.Context, engine string) (EngineLoginStartDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return EngineLoginStartDTO{}, err
	}
	eng := strings.ToLower(strings.TrimSpace(engine))
	drv, ok := s.drivers[eng]
	if !ok {
		return EngineLoginStartDTO{}, apperr.New(apperr.CodeInvalidInput, "不支持的智能体引擎")
	}

	// 启动新一轮授权前先取消同一引擎遗留的未完成登录，防止多进程竞争
	s.cancelLoginsByKey(eng)

	settings := config.LoadProfileSettings(sess.ProfileDir)
	openFn := func(authURL string) error {
		cleaned := strings.TrimSpace(authURL)
		if cleaned == "" {
			return nil
		}
		if s.bus != nil {
			s.bus.Emit(events.AgentLoginURL, events.AgentLoginURLPayload{
				ProfileID: sess.Meta.ID,
				Engine:    eng,
				AuthURL:   cleaned,
			})
		}
		return s.openAuthBrowser(cleaned)
	}

	handle, err := drv.StartLogin(sess.Ctx, settings.AgentCredentialMode, sess.ProfileDir, openFn)
	if err != nil {
		return EngineLoginStartDTO{}, apperr.Wrap(apperr.CodeInternal, apperr.MessageOf(err, "无法启动引擎授权，请稍后重试"), err)
	}
	s.mu.Lock()
	s.logins[handle.ID()] = activeLoginEntry{engine: eng, handle: handle}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.logins, handle.ID())
		s.mu.Unlock()
	}()

	waitErr := handle.Wait()
	if waitErr != nil {
		if errors.Is(waitErr, context.Canceled) || ctx.Err() != nil {
			return EngineLoginStartDTO{LoginID: handle.ID(), Engine: eng}, nil
		}
		return EngineLoginStartDTO{}, apperr.Wrap(apperr.CodeInternal, apperr.MessageOf(waitErr, "等待引擎授权失败，请重试"), waitErr)
	}
	return EngineLoginStartDTO{LoginID: handle.ID(), Engine: eng}, nil
}

// CancelEngineLogin 支持传入具体 loginId 或引擎名称（如 "codebuddy"）立即中断正在等待的浏览器授权。
func (s *AgentService) CancelEngineLogin(loginIDOrEngine string) error {
	s.cancelLoginsByKey(strings.TrimSpace(loginIDOrEngine))
	return nil
}

func (s *AgentService) cancelLoginsByKey(key string) {
	if key == "" {
		return
	}
	lower := strings.ToLower(key)
	var targets []agentharness.LoginHandle
	s.mu.Lock()
	for id, entry := range s.logins {
		if id == key || entry.engine == lower {
			targets = append(targets, entry.handle)
			delete(s.logins, id)
		}
	}
	s.mu.Unlock()
	for _, h := range targets {
		h.Cancel()
	}
}

func (s *AgentService) openAuthBrowser(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return apperr.New(apperr.CodeInvalidInput, "无效的登录授权链接")
	}
	target := u.String()
	if s.app != nil {
		if err := s.app.Browser.OpenURL(target); err == nil {
			return nil
		}
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}
