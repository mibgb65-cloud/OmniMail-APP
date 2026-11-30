package mcpserver

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

var validPresets = map[string]bool{
	"claude_code": true, "deepseek": true, "codex": true, "cursor": true, "openclaw": true, "generic": true,
}

var validScopes = map[string]bool{
	ScopeReadMeta: true, ScopeReadBody: true, ScopeWriteDraft: true, ScopeSendMail: true,
}

func GenerateProfileBoundToken(profileID string) (plain, prefix, hashHex string, err error) {
	rnd := make([]byte, 32)
	if _, err := rand.Read(rnd); err != nil {
		return "", "", "", err
	}
	secret := hex.EncodeToString(rnd)
	cleanProf := strings.TrimSpace(profileID)
	if cleanProf == "" {
		cleanProf = "personal"
	}
	plain = fmt.Sprintf("om_mcp_%s.%s", cleanProf, secret)
	prefix = fmt.Sprintf("om_mcp_%s***%s", secret[:4], secret[len(secret)-4:])
	sum := sha256.Sum256([]byte(plain))
	return plain, prefix, hex.EncodeToString(sum[:]), nil
}

func ParseTokenProfileID(token string) (string, bool) {
	tok := strings.TrimSpace(token)
	if !strings.HasPrefix(tok, "om_mcp_") || len(tok) < 20 {
		return "", false
	}
	rest := strings.TrimPrefix(tok, "om_mcp_")
	if dot := strings.LastIndexByte(rest, '.'); dot > 0 && dot+1 < len(rest) {
		return rest[:dot], true
	}
	return "", true
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

func normalizeKeyFields(name, preset, sendPolicy string, scopes, accountIDs []string, hourlyLimit int) (string, string, string, []string, []string, int, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || len([]rune(cleanName)) > 64 {
		return "", "", "", nil, nil, 0, apperr.New(apperr.CodeInvalidInput, "请输入 1~64 字符的客户端名称")
	}
	cleanPreset := strings.ToLower(strings.TrimSpace(preset))
	if !validPresets[cleanPreset] {
		cleanPreset = "generic"
	}
	var outScopes []string
	seenScope := map[string]bool{}
	for _, sc := range scopes {
		if s := strings.TrimSpace(sc); validScopes[s] && !seenScope[s] {
			seenScope[s], outScopes = true, append(outScopes, s)
		}
	}
	if len(outScopes) == 0 {
		outScopes = []string{ScopeReadMeta}
	}
	policy := strings.ToLower(strings.TrimSpace(sendPolicy))
	if policy != SendPolicyDisabled && policy != SendPolicyApproval && policy != SendPolicyDirectControlled {
		policy = SendPolicyApproval
	}
	if policy != SendPolicyDisabled && !seenScope[ScopeSendMail] {
		outScopes = append(outScopes, ScopeSendMail)
	}
	limit := min(60, max(1, hourlyLimit))
	if hourlyLimit <= 0 {
		limit = 10
	}
	outAccs := make([]string, 0, len(accountIDs))
	seenAcc := map[string]bool{}
	for _, id := range accountIDs {
		if a := strings.TrimSpace(id); a != "" && !seenAcc[a] {
			seenAcc[a], outAccs = true, append(outAccs, a)
		}
	}
	return cleanName, cleanPreset, policy, outScopes, outAccs, limit, nil
}

func CreateClientKey(db *sql.DB, profileID string, req CreateClientKeyRequest, endpointURL string) (CreateClientKeyResponse, error) {
	name, preset, policy, scopes, accIDs, limit, err := normalizeKeyFields(req.Name, req.Preset, req.SendPolicy, req.Scopes, req.AllowedAccountIDs, req.HourlySendLimit)
	if err != nil {
		return CreateClientKeyResponse{}, err
	}
	plain, prefix, hashHex, err := GenerateProfileBoundToken(profileID)
	if err != nil {
		return CreateClientKeyResponse{}, err
	}
	idBytes := make([]byte, 5)
	_, _ = rand.Read(idBytes)
	now := time.Now().UnixMilli()
	id := fmt.Sprintf("mcpcli-%d-%s", now, hex.EncodeToString(idBytes))
	scopesJ, _ := json.Marshal(scopes)
	accsJ, _ := json.Marshal(accIDs)
	otpInt := boolToInt(req.AllowOTPPlaintext)
	_, err = db.Exec(`
		INSERT INTO mcp_clients (id, name, preset, token_prefix, token_hash, scopes_json, allowed_account_ids_json,
			send_policy, hourly_send_limit, allow_otp_plaintext, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, name, preset, prefix, hashHex, string(scopesJ), string(accsJ), policy, limit, otpInt, now, now)
	if err != nil {
		return CreateClientKeyResponse{}, err
	}
	return CreateClientKeyResponse{
		Client: ClientKeyDTO{
			ID: id, Name: name, Preset: preset, TokenPrefix: prefix, Scopes: scopes, AllowedAccountIDs: accIDs,
			SendPolicy: policy, HourlySendLimit: limit, AllowOTPPlaintext: req.AllowOTPPlaintext, CreatedAt: now, UpdatedAt: now,
		},
		PlainToken: plain, EndpointURL: endpointURL,
	}, nil
}

func UpdateClientKey(db *sql.DB, req UpdateClientKeyRequest) (ClientKeyDTO, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return ClientKeyDTO{}, apperr.New(apperr.CodeInvalidInput, "缺少客户端密钥 ID")
	}
	name, preset, policy, scopes, accIDs, limit, err := normalizeKeyFields(req.Name, req.Preset, req.SendPolicy, req.Scopes, req.AllowedAccountIDs, req.HourlySendLimit)
	if err != nil {
		return ClientKeyDTO{}, err
	}
	scopesJ, _ := json.Marshal(scopes)
	accsJ, _ := json.Marshal(accIDs)
	now := time.Now().UnixMilli()
	res, err := db.Exec(`
		UPDATE mcp_clients SET name=?, preset=?, scopes_json=?, allowed_account_ids_json=?,
			send_policy=?, hourly_send_limit=?, allow_otp_plaintext=?, updated_at=?
		WHERE id=? AND revoked_at IS NULL
	`, name, preset, string(scopesJ), string(accsJ), policy, limit, boolToInt(req.AllowOTPPlaintext), now, id)
	if err != nil {
		return ClientKeyDTO{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ClientKeyDTO{}, apperr.New(apperr.CodeNotFound, "未找到有效的客户端密钥")
	}
	return getClientByID(db, id)
}

func RevokeClientKey(db *sql.DB, id string) error {
	now := time.Now().UnixMilli()
	res, err := db.Exec(`UPDATE mcp_clients SET revoked_at=?, updated_at=? WHERE id=? AND revoked_at IS NULL`, now, now, strings.TrimSpace(id))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.New(apperr.CodeNotFound, "未找到该密钥或已吊销")
	}
	_, _ = db.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE client_id=? AND state=?`, ApprovalRejected, now, id, ApprovalPending)
	return nil
}

func AuthenticateToken(db *sql.DB, rawToken string) (ClientKeyDTO, error) {
	incomingHash := HashToken(rawToken)
	rows, err := db.Query(`SELECT id, name, COALESCE(detected_client,''), preset, token_prefix, token_hash, scopes_json, allowed_account_ids_json,
		send_policy, hourly_send_limit, allow_otp_plaintext, revoked_at, last_used_at, created_at, updated_at FROM mcp_clients WHERE revoked_at IS NULL`)
	if err != nil {
		return ClientKeyDTO{}, apperr.New(apperr.CodeMcpUnauthorized, "校验访问令牌失败")
	}
	defer rows.Close()
	var matched *ClientKeyDTO
	for rows.Next() {
		if dto, storedHash, ok := scanClientRow(rows); ok && len(storedHash) == len(incomingHash) &&
			subtle.ConstantTimeCompare([]byte(storedHash), []byte(incomingHash)) == 1 {
			cp := dto
			matched = &cp
		}
	}
	if matched == nil {
		return ClientKeyDTO{}, apperr.New(apperr.CodeMcpUnauthorized, "无效或已吊销的 MCP 客户端密钥")
	}
	now := time.Now().UnixMilli()
	_, _ = db.Exec(`UPDATE mcp_clients SET last_used_at=? WHERE id=?`, now, matched.ID)
	matched.LastUsedAt = now
	return *matched, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
