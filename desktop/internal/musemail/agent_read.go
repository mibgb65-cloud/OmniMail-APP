package musemail

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
)

type agentCursor struct {
	Connection string
	Upstream   string
	Seen       map[string]bool
}

// 智能体读取使用独立游标和取消上下文，避免中断桌面上正在浏览的列表。
func (m *Manager) AgentListThreads(ctx context.Context, sess *profilemgr.Session, cursor string) (ThreadListDTO, error) {
	if len(cursor) > 128 {
		return ThreadListDTO{}, apperr.New(apperr.CodeInvalidInput, "Muse 会话游标无效")
	}
	state, email, err := m.agentReadState(sess)
	if err != nil {
		return ThreadListDTO{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	gateway, connection, err := m.ensureVerifiedSession(ctx, state, email)
	if err != nil {
		return ThreadListDTO{}, err
	}
	m.mu.Lock()
	page := agentCursor{Connection: connection, Seen: map[string]bool{}}
	if cursor != "" {
		var ok bool
		page, ok = state.agentCursors[cursor]
		if !ok || page.Connection != connection {
			m.mu.Unlock()
			return ThreadListDTO{}, apperr.New(apperr.CodeInvalidInput, "Muse 连接已变化，请重新读取会话列表")
		}
	}
	m.mu.Unlock()
	raw, err := gateway.ListThreadsRaw(ctx, page.Upstream)
	if err != nil {
		return ThreadListDTO{}, classifyContextOrNetErr(err)
	}
	items, next, err := parseThreadListPayload(raw)
	if err != nil {
		return ThreadListDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activeState != state || state.connID != connection || !state.bound || ctx.Err() != nil {
		return ThreadListDTO{}, errCancelled()
	}
	nextCursor := ""
	if next != "" && next != page.Upstream && !page.Seen[next] {
		seen := map[string]bool{}
		for key, value := range page.Seen {
			seen[key] = value
		}
		seen[next] = true
		nextCursor = randomOpaqueToken()
		state.agentCursors[nextCursor] = agentCursor{Connection: connection, Upstream: next, Seen: seen}
	}
	return ThreadListDTO{Email: email, AccountName: state.accountName, Threads: items, NextCursor: nextCursor, HasMore: nextCursor != "", LastRefreshedAt: time.Now().UnixMilli()}, nil
}

func (m *Manager) AgentGetThread(ctx context.Context, sess *profilemgr.Session, id string) (ThreadDetailDTO, error) {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > maxThreadIDLen {
		return ThreadDetailDTO{}, apperr.New(apperr.CodeInvalidInput, "Muse 会话引用无效")
	}
	state, email, err := m.agentReadState(sess)
	if err != nil {
		return ThreadDetailDTO{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	gateway, connection, err := m.ensureVerifiedSession(ctx, state, email)
	if err != nil {
		return ThreadDetailDTO{}, err
	}
	raw, err := gateway.GetThreadRaw(ctx, id)
	if err != nil {
		return ThreadDetailDTO{}, classifyContextOrNetErr(err)
	}
	detail, err := parseThreadDetailPayload(id, email, raw)
	if err != nil {
		return ThreadDetailDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activeState != state || state.connID != connection || !state.bound || ctx.Err() != nil {
		return ThreadDetailDTO{}, errCancelled()
	}
	return detail, nil
}

func (m *Manager) agentReadState(sess *profilemgr.Session) (*profileRuntimeState, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if sess == nil || sess.Ctx.Err() != nil || m.activeState == nil || m.activeState.profileID != sess.Meta.ID || !m.activeState.bound {
		return nil, "", errNotLoggedIn()
	}
	return m.activeState, m.activeState.boundEmail, nil
}
