package mcpserver

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode"
)

type sessionPeerEntry struct {
	ClientID string
	PeerName string
}

var defaultPresetNames = map[string]bool{
	"claude code":      true,
	"deepseek":         true,
	"deepseek harness": true,
	"codex":            true,
	"cursor":           true,
	"openclaw":         true,
	"自定义":              true,
	"custom":           true,
	"mcp client":       true,
}

var genericHTTPRuntimes = map[string]bool{
	"node":            true,
	"node-fetch":      true,
	"undici":          true,
	"go-http-client":  true,
	"python-httpx":    true,
	"python-requests": true,
	"aiohttp":         true,
	"python-urllib":   true,
	"axios":           true,
	"okhttp":          true,
	"java":            true,
	"curl":            true,
	"wget":            true,
	"powershell":      true,
	"mozilla":         true,
}

func SanitizeClientPeerName(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	clean := strings.TrimSpace(b.String())
	if clean == "" {
		return ""
	}
	runes := []rune(clean)
	if len(runes) > 48 {
		return string(runes[:48])
	}
	return clean
}

func ExtractAgentFromUserAgent(ua string) string {
	trimmed := strings.TrimSpace(ua)
	if trimmed == "" {
		return ""
	}
	firstTok := trimmed
	if idx := strings.IndexAny(firstTok, " \t;"); idx > 0 {
		firstTok = firstTok[:idx]
	}
	prod := firstTok
	if slash := strings.IndexByte(prod, '/'); slash > 0 {
		prod = prod[:slash]
	}
	prod = SanitizeClientPeerName(prod)
	if prod == "" || genericHTTPRuntimes[strings.ToLower(prod)] {
		return ""
	}
	return prod
}

func IsDefaultPresetLabel(name string) bool {
	return defaultPresetNames[strings.ToLower(strings.TrimSpace(name))]
}

func ResolveEffectiveClientName(client ClientKeyDTO, livePeer string) string {
	peer := SanitizeClientPeerName(firstNonEmpty(livePeer, client.DetectedClient))
	base := strings.TrimSpace(client.Name)
	if peer == "" {
		return firstNonEmpty(base, "MCP Client")
	}
	if base == "" || IsDefaultPresetLabel(base) || strings.EqualFold(peer, base) {
		return peer
	}
	return fmt.Sprintf("%s · %s", peer, base)
}

func UpdateClientDetectedPeer(db *sql.DB, clientID, peer string) {
	clean := SanitizeClientPeerName(peer)
	if db == nil || strings.TrimSpace(clientID) == "" || clean == "" {
		return
	}
	_, _ = db.Exec(
		`UPDATE mcp_clients SET detected_client=?, updated_at=? WHERE id=? AND detected_client<>?`,
		clean, time.Now().UnixMilli(), strings.TrimSpace(clientID), clean,
	)
}

func buildInitAuditSummary(protoVer, peerName, peerVer string) string {
	ver := SanitizeClientPeerName(peerVer)
	if peerName == "" {
		return fmt.Sprintf("MCP 会话握手 · 协议 %s", protoVer)
	}
	if ver != "" {
		return fmt.Sprintf("MCP 会话握手 · 客户端 %s v%s（协议 %s）", peerName, ver, protoVer)
	}
	return fmt.Sprintf("MCP 会话握手 · 客户端 %s（协议 %s）", peerName, protoVer)
}

func (m *Manager) rememberPeer(sessionID, clientID, peerName string) {
	cleanPeer := SanitizeClientPeerName(peerName)
	if sessionID != "" {
		m.sessions.Store(sessionID, sessionPeerEntry{ClientID: clientID, PeerName: cleanPeer})
	}
	if clientID != "" && cleanPeer != "" {
		m.clientPeers.Store(clientID, cleanPeer)
	}
}

func (m *Manager) lookupPeer(sessionID, clientID string) string {
	if sessionID != "" {
		if v, ok := m.sessions.Load(sessionID); ok {
			if ent, ok := v.(sessionPeerEntry); ok && ent.ClientID == clientID && ent.PeerName != "" {
				return ent.PeerName
			}
		}
	}
	if clientID != "" {
		if v, ok := m.clientPeers.Load(clientID); ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}
