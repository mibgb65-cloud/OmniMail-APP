package mcpserver

import (
	"crypto/subtle"
	"io"
	"net/http"
	"strings"

	"omnimail/internal/apperr"
)

func parseEphemeralProfileID(token string) (string, bool) {
	tok := strings.TrimSpace(token)
	if !IsEphemeralToken(tok) || len(tok) < 32 {
		return "", false
	}
	rest := strings.TrimPrefix(tok, ephemeralTokenPrefix)
	dot := strings.LastIndexByte(rest, '.')
	if dot <= 0 || dot+1 >= len(rest) {
		return "", false
	}
	return rest[:dot], true
}

func (m *Manager) authenticateEphemeralToken(rawToken string) (*ephemeralLease, bool) {
	incomingHash := HashToken(rawToken)
	var matched *ephemeralLease
	m.ephemeralKeys.Range(func(_, v any) bool {
		ent, ok := v.(ephemeralLease)
		if ok && len(ent.TokenHash) == len(incomingHash) &&
			subtle.ConstantTimeCompare([]byte(ent.TokenHash), []byte(incomingHash)) == 1 {
			cp := ent
			matched = &cp
			return false
		}
		return true
	})
	return matched, matched != nil
}

func (m *Manager) authorizeEphemeralHTTPRequest(w http.ResponseWriter, r *http.Request, token, transport string) (*GuardContext, bool) {
	if transport != TransportMCP {
		writeHTTPError(w, http.StatusUnauthorized, apperr.CodeMcpUnauthorized, "内置临时令牌仅支持 MCP 协议通道")
		return nil, false
	}
	tokenProfID, validFmt := parseEphemeralProfileID(token)
	if !validFmt || len(token) > 256 {
		writeHTTPError(w, http.StatusUnauthorized, apperr.CodeMcpUnauthorized, "访问密钥格式无效")
		return nil, false
	}
	sess, activeProfID, locked := m.profMgr.InspectActiveState()
	if locked || sess == nil || sess.DB == nil {
		m.clearEphemeralLeases()
		writeHTTPError(w, http.StatusLocked, apperr.CodeMcpProfileLocked, "当前工作空间已处于 PIN 锁定态，已熔断智能体会话")
		return nil, false
	}
	if tokenProfID != "" && (activeProfID == "" || tokenProfID != activeProfID || tokenProfID != sess.Meta.ID) {
		writeHTTPError(w, http.StatusConflict, apperr.CodeMcpProfileInactive, "临时会话所属工作空间当前处于非活跃状态")
		return nil, false
	}
	lease, ok := m.authenticateEphemeralToken(token)
	if !ok || lease.ProfileID != sess.Meta.ID {
		writeHTTPError(w, http.StatusUnauthorized, apperr.CodeMcpUnauthorized, "内置临时访问凭证已失效或已被吊销")
		return nil, false
	}
	sid := strings.TrimSpace(r.Header.Get(HeaderSessionID))
	r.Body = http.MaxBytesReader(w, io.NopCloser(io.LimitReader(r.Body, MaxRequestBodyBytes+1)), MaxRequestBodyBytes)
	return &GuardContext{
		Session:             sess,
		Client:              lease.Client,
		SessionID:           sid,
		EffectiveClientName: lease.EffectiveName,
		InternalLease:       lease,
	}, true
}
