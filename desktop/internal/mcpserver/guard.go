package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

const MaxRequestBodyBytes = 1 << 20 // 1 MiB

type GuardContext struct {
	projectMaterial     func(string) string
	omniDraftVersions   map[string]string
	omniDraft           *omniDraftGuard
	omniCalendar        *omniCalendarGuard
	Ctx                 context.Context
	Session             *profilemgr.Session
	Client              ClientKeyDTO
	SessionID           string
	EffectiveClientName string
	InternalLease       *ephemeralLease
}

func FormatLoopbackListenAddr(port int) (string, error) {
	if err := config.ValidateMcpPort(port); err != nil {
		return "", err
	}
	return fmt.Sprintf("127.0.0.1:%d", port), nil
}

func IsAllowedHostHeader(hostHeader string, expectedPort int) bool {
	h := strings.TrimSpace(hostHeader)
	if h == "" {
		return false
	}
	host, portStr, err := net.SplitHostPort(h)
	if err != nil {
		return false
	}
	p, err := strconv.Atoi(portStr)
	if err != nil || p != expectedPort {
		return false
	}
	switch strings.ToLower(host) {
	case "127.0.0.1", "localhost", "::1":
		return true
	default:
		return false
	}
}

func IsAllowedOriginHeader(originHeader string) bool {
	orig := strings.TrimSpace(originHeader)
	if orig == "" {
		return true
	}
	u, err := url.Parse(orig)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" {
		return false
	}
	if port := u.Port(); port != "" {
		n, pErr := strconv.Atoi(port)
		if pErr != nil || n < 1 || n > 65535 {
			return false
		}
	}
	return true
}

func ExtractBearerToken(authHeader string) (string, bool) {
	raw := strings.TrimSpace(authHeader)
	if len(raw) <= 7 || !strings.EqualFold(raw[:7], "bearer ") {
		return "", false
	}
	tok := strings.TrimSpace(raw[7:])
	if tok == "" {
		return "", false
	}
	return tok, true
}

func writeHTTPError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func (m *Manager) authorizeHTTPRequest(w http.ResponseWriter, r *http.Request, boundPort int, transport string) (*GuardContext, bool) {
	if !IsAllowedHostHeader(r.Host, boundPort) {
		writeHTTPError(w, http.StatusForbidden, apperr.CodeMcpForbidden, "无效的请求来源，仅允许本机回环地址访问")
		return nil, false
	}
	if !IsAllowedOriginHeader(r.Header.Get("Origin")) {
		writeHTTPError(w, http.StatusForbidden, apperr.CodeMcpForbidden, "无效的来源地址，已拦截跨站请求")
		return nil, false
	}
	token, ok := ExtractBearerToken(r.Header.Get("Authorization"))
	if !ok {
		w.Header().Set("WWW-Authenticate", `Bearer realm="OmniMail"`)
		writeHTTPError(w, http.StatusUnauthorized, apperr.CodeMcpUnauthorized, "缺少 Authorization: Bearer 访问密钥")
		return nil, false
	}
	if IsEphemeralToken(token) {
		return m.authorizeEphemeralHTTPRequest(w, r, token, transport)
	}
	tokenProfID, validFmt := ParseTokenProfileID(token)
	if !validFmt || len(token) > 256 {
		writeHTTPError(w, http.StatusUnauthorized, apperr.CodeMcpUnauthorized, "访问密钥格式无效")
		return nil, false
	}

	sess, activeProfID, locked := m.profMgr.InspectActiveState()
	if tokenProfID != "" && activeProfID != "" && tokenProfID != activeProfID {
		writeHTTPError(w, http.StatusConflict, apperr.CodeMcpProfileInactive, "密钥所属工作空间当前处于非活跃状态")
		return nil, false
	}
	if locked || sess == nil || sess.DB == nil {
		writeHTTPError(w, http.StatusLocked, apperr.CodeMcpProfileLocked, "当前工作空间已锁定，已暂停外部智能体请求")
		return nil, false
	}

	settings := config.LoadProfileSettings(sess.ProfileDir)
	if !settings.McpEnabled {
		writeHTTPError(w, http.StatusServiceUnavailable, apperr.CodeMcpDisabled, "本地 MCP 服务未启用")
		return nil, false
	}
	if settings.McpPaused {
		writeHTTPError(w, http.StatusServiceUnavailable, apperr.CodeMcpPaused, "本地 MCP 服务已暂停")
		return nil, false
	}
	if tokenProfID != "" && tokenProfID != sess.Meta.ID {
		writeHTTPError(w, http.StatusConflict, apperr.CodeMcpProfileInactive, "密钥所属工作空间当前处于非活跃状态")
		return nil, false
	}

	client, err := AuthenticateToken(sess.DB, token, transport)
	if err != nil {
		writeHTTPError(w, http.StatusUnauthorized, apperr.CodeMcpUnauthorized, "密钥无效、已撤销或未授权此接入方式")
		return nil, false
	}
	if transport == TransportAPI {
		return &GuardContext{Session: sess, Client: client, EffectiveClientName: client.Name}, true
	}
	sid := strings.TrimSpace(r.Header.Get(HeaderSessionID))
	livePeer := m.lookupPeer(sid, client.ID)
	if livePeer == "" && client.DetectedClient == "" {
		if uaPeer := ExtractAgentFromUserAgent(r.Header.Get("User-Agent")); uaPeer != "" {
			livePeer, client.DetectedClient = uaPeer, uaPeer
			m.rememberPeer(sid, client.ID, uaPeer)
			UpdateClientDetectedPeer(sess.DB, client.ID, uaPeer)
		}
	}
	effName := ResolveEffectiveClientName(client, livePeer)
	r.Body = http.MaxBytesReader(w, io.NopCloser(io.LimitReader(r.Body, MaxRequestBodyBytes+1)), MaxRequestBodyBytes)
	return &GuardContext{Session: sess, Client: client, SessionID: sid, EffectiveClientName: effName}, true
}

func clientHasScope(client ClientKeyDTO, required string) bool {
	for _, s := range client.Scopes {
		if s == required {
			return true
		}
	}
	return false
}

func clientAllowsAccount(client ClientKeyDTO, accountID string) bool {
	if client.AllAccounts {
		return true
	}
	for _, a := range client.AllowedAccountIDs {
		if a == accountID {
			return true
		}
	}
	return false
}
