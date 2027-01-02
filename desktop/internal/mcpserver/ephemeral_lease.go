package mcpserver

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

const ephemeralTokenPrefix = "om_mcp_ephemeral."
const internalClientPrefix = "mcpcli-internal-"

type ephemeralLease struct {
	ctx             context.Context
	cancel          context.CancelFunc
	PinnedWorkspace *WorkspaceContextDTO
	LeaseID         string
	ProfileID       string
	EngineName      string
	AgentSessionID  string
	AgentTurnID     string
	TokenHash       string
	ShadowClientID  string
	EffectiveName   string
	Client          ClientKeyDTO
	CreatedAtUnixMs int64
}

func (m *Manager) HasActiveInternalLeases() bool {
	return m.hasActiveEphemeralLeases()
}

func (m *Manager) hasActiveEphemeralLeases() bool {
	found := false
	m.ephemeralKeys.Range(func(_, _ any) bool {
		found = true
		return false
	})
	return found
}

func (m *Manager) clearEphemeralLeases() {
	m.ephemeralKeys.Range(func(k, _ any) bool {
		m.dropLease(k)
		return true
	})
}

func IsEphemeralToken(token string) bool {
	return strings.HasPrefix(strings.TrimSpace(token), ephemeralTokenPrefix)
}

func enginePresetAndDisplayName(engineName string) (preset, display string) {
	switch strings.ToLower(strings.TrimSpace(engineName)) {
	case "codex":
		return "codex", "Codex"
	case "claude", "claude_code":
		return "claude_code", "Claude Code"
	case "agy", "antigravity":
		return "generic", "Antigravity"
	default:
		return "generic", firstNonEmpty(SanitizeClientPeerName(engineName), "OmniMail Agent")
	}
}

func ensureInternalShadowClient(db *sql.DB, engineName string) (string, error) {
	preset, display := enginePresetAndDisplayName(engineName)
	safeEngine := firstNonEmpty(strings.ToLower(strings.TrimSpace(engineName)), "agent")
	id := internalClientPrefix + safeEngine
	tokenHash := "internal-ephemeral-shadow-" + safeEngine
	now := time.Now().UnixMilli()
	_, err := db.Exec(`
		INSERT INTO mcp_clients (
			id, name, preset, token_prefix, token_hash, scopes_json, allowed_account_ids_json,
			send_policy, hourly_send_limit, allow_otp_plaintext, revoked_at, created_at, updated_at, transport, all_accounts
		) VALUES (?, ?, ?, 'internal***lease', ?, '[]', '[]', 'approval', 10, 0, ?, ?, ?, 'mcp', 1)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name, preset=excluded.preset, revoked_at=excluded.revoked_at
	`, id, display, preset, tokenHash, now, now, now)
	return id, err
}

// IssueInternalAgentLease 为内置侧栏智能体会话签发仅驻留内存的临时 MCP Bearer 凭证；
// 当外置固定端口 MCP 未启用时，自动在 127.0.0.1:0 拉起仅接受临时凭证的回环监听。
func (m *Manager) IssueInternalAgentLease(sess *profilemgr.Session, engineName string) (endpointURL, bearerToken, leaseID string, revoke func(), err error) {
	return m.IssueInternalAgentTurnLease(sess, engineName, "", "")
}

func (m *Manager) IssueInternalAgentTurnLease(sess *profilemgr.Session, engineName, agentSessionID, agentTurnID string) (endpointURL, bearerToken, leaseID string, revoke func(), err error) {
	return m.IssueWorkspaceLease(sess, engineName, agentSessionID, agentTurnID, nil)
}

// IssueWorkspaceLease 将排队时的选中项绑定到单次调用，其他连接继续读取当前视图。
func (m *Manager) IssueWorkspaceLease(sess *profilemgr.Session, engineName, agentSessionID, agentTurnID string, workspace *WorkspaceContextDTO) (endpointURL, bearerToken, leaseID string, revoke func(), err error) {
	if sess == nil || sess.DB == nil {
		return "", "", "", nil, apperr.New(apperr.CodeMcpProfileInactive, "当前工作空间未就绪")
	}
	shadowID, err := ensureInternalShadowClient(sess.DB, engineName)
	if err != nil {
		return "", "", "", nil, err
	}
	rnd := make([]byte, 32)
	if _, err := rand.Read(rnd); err != nil {
		return "", "", "", nil, err
	}
	idBytes := make([]byte, 6)
	_, _ = rand.Read(idBytes)
	leaseID = "lease-" + hex.EncodeToString(idBytes)
	profID := firstNonEmpty(strings.TrimSpace(sess.Meta.ID), "personal")
	bearerToken = fmt.Sprintf("%s%s.%s", ephemeralTokenPrefix, profID, hex.EncodeToString(rnd))
	preset, display := enginePresetAndDisplayName(engineName)
	now := time.Now().UnixMilli()

	lease := ephemeralLease{
		LeaseID: leaseID, ProfileID: profID, EngineName: strings.ToLower(strings.TrimSpace(engineName)),
		AgentSessionID: strings.TrimSpace(agentSessionID), AgentTurnID: strings.TrimSpace(agentTurnID),
		TokenHash: HashToken(bearerToken), ShadowClientID: shadowID, EffectiveName: display, CreatedAtUnixMs: now,
		Client: internalAgentClient(shadowID, display, preset, now),
	}
	if workspace != nil {
		if err := workspace.Validate(); err != nil {
			return "", "", "", nil, err
		}
		if workspace.ProfileID != "" && workspace.ProfileID != sess.Meta.ID {
			return "", "", "", nil, apperr.New(apperr.CodeMcpProfileInactive, "引用来自其他工作空间")
		}
		snapshot := *workspace
		snapshot.References = append([]WorkspaceReference(nil), workspace.References...)
		lease.PinnedWorkspace = &snapshot
		lease.Client.automated = workspace.Automated
		lease.Client.taskAccess = workspace.TaskAccess
	}
	lease.ctx, lease.cancel = context.WithCancel(sess.Ctx)
	m.ephemeralKeys.Store(leaseID, lease)
	port, lErr := m.ensureInternalListener(sess)
	if lErr != nil {
		m.dropLease(leaseID)
		return "", "", "", nil, lErr
	}
	endpointURL = m.EndpointURL(port)
	revoke = func() { m.RevokeInternalAgentLease(leaseID) }
	m.emitStatusChanged()
	return endpointURL, bearerToken, leaseID, revoke, nil
}

func (m *Manager) RevokeInternalAgentLease(leaseID string) {
	if strings.TrimSpace(leaseID) == "" {
		return
	}
	m.dropLease(strings.TrimSpace(leaseID))
	sess, _, locked := m.profMgr.InspectActiveState()
	if locked || sess == nil {
		m.stopListener()
		return
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if !settings.McpEnabled && !m.hasActiveEphemeralLeases() {
		m.stopListener()
	}
	m.emitStatusChanged()
}

func (m *Manager) dropLease(key any) {
	value, ok := m.ephemeralKeys.LoadAndDelete(key)
	if !ok {
		return
	}
	if lease, ok := value.(ephemeralLease); ok && lease.cancel != nil {
		lease.cancel()
	}
}
