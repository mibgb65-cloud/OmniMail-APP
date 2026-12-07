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

func CreateClientKey(db *sql.DB, profileID string, req CreateClientKeyRequest, endpointURL string) (CreateClientKeyResponse, error) {
	if err := normalizeKeyRequest(db, &req, false); err != nil {
		return CreateClientKeyResponse{}, err
	}
	plain, prefix, hashHex, err := GenerateProfileBoundToken(profileID)
	if err != nil {
		return CreateClientKeyResponse{}, err
	}
	idBytes := make([]byte, 5)
	if _, err := rand.Read(idBytes); err != nil {
		return CreateClientKeyResponse{}, err
	}
	now := time.Now().UnixMilli()
	id := fmt.Sprintf("mcpcli-%d-%s", now, hex.EncodeToString(idBytes))
	scopesJ, _ := json.Marshal(req.Scopes)
	accsJ, _ := json.Marshal(req.AllowedAccountIDs)
	otpInt := boolToInt(req.AllowOTPPlaintext)
	_, err = db.Exec(`
		INSERT INTO mcp_clients (id, name, preset, token_prefix, token_hash, scopes_json, allowed_account_ids_json,
			send_policy, hourly_send_limit, allow_otp_plaintext, created_at, updated_at, transport, all_accounts)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, req.Name, req.Preset, prefix, hashHex, string(scopesJ), string(accsJ), req.SendPolicy,
		req.HourlySendLimit, otpInt, now, now, req.Transport, req.AllAccounts)
	if err != nil {
		return CreateClientKeyResponse{}, err
	}
	if req.Transport == TransportAPI {
		endpointURL = strings.TrimSuffix(endpointURL, "/mcp") + apiPrefix
	}
	client, err := getClientByID(db, id)
	return CreateClientKeyResponse{Client: client, PlainToken: plain, EndpointURL: endpointURL}, err
}

func UpdateClientKey(db *sql.DB, req UpdateClientKeyRequest) (ClientKeyDTO, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return ClientKeyDTO{}, apperr.New(apperr.CodeInvalidInput, "缺少客户端密钥 ID")
	}
	current, err := getClientByID(db, id)
	if err != nil {
		return ClientKeyDTO{}, err
	}
	fields := CreateClientKeyRequest{
		Name: req.Name, Preset: req.Preset, Scopes: req.Scopes, AllowedAccountIDs: req.AllowedAccountIDs,
		AllAccounts: req.AllAccounts, Transport: current.Transport, SendPolicy: req.SendPolicy,
		HourlySendLimit: req.HourlySendLimit, AllowOTPPlaintext: req.AllowOTPPlaintext,
	}
	if err := normalizeKeyRequest(db, &fields, current.SendPolicy == SendPolicyDirectControlled); err != nil {
		return ClientKeyDTO{}, err
	}
	scopesJ, _ := json.Marshal(fields.Scopes)
	accsJ, _ := json.Marshal(fields.AllowedAccountIDs)
	now := time.Now().UnixMilli()
	res, err := db.Exec(`
		UPDATE mcp_clients SET name=?, preset=?, scopes_json=?, allowed_account_ids_json=?,
			send_policy=?, hourly_send_limit=?, allow_otp_plaintext=?, updated_at=?, all_accounts=?
		WHERE id=? AND revoked_at IS NULL AND (? <> 'direct_controlled' OR send_policy='direct_controlled')
	`, fields.Name, fields.Preset, string(scopesJ), string(accsJ), fields.SendPolicy,
		fields.HourlySendLimit, fields.AllowOTPPlaintext, now, fields.AllAccounts, id, fields.SendPolicy)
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

func AuthenticateToken(db *sql.DB, rawToken string, transport string) (ClientKeyDTO, error) {
	incomingHash := HashToken(rawToken)
	rows, err := db.Query(`SELECT `+clientColumns+` FROM mcp_clients WHERE revoked_at IS NULL AND transport=?`, transport)
	if err != nil {
		return ClientKeyDTO{}, apperr.New(apperr.CodeMcpUnauthorized, "校验访问令牌失败")
	}
	var matched *ClientKeyDTO
	for rows.Next() {
		if dto, storedHash, ok := scanClientRow(rows); ok && len(storedHash) == len(incomingHash) &&
			subtle.ConstantTimeCompare([]byte(storedHash), []byte(incomingHash)) == 1 {
			cp := dto
			matched = &cp
		}
	}
	rowErr := rows.Err()
	_ = rows.Close()
	if rowErr != nil || matched == nil {
		return ClientKeyDTO{}, apperr.New(apperr.CodeMcpUnauthorized, "无效或已吊销的 MCP 客户端密钥")
	}
	now := time.Now().UnixMilli()
	res, err := db.Exec(`UPDATE mcp_clients SET last_used_at=? WHERE id=? AND revoked_at IS NULL`, now, matched.ID)
	if err != nil {
		return ClientKeyDTO{}, apperr.New(apperr.CodeMcpUnauthorized, "校验访问令牌失败")
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ClientKeyDTO{}, apperr.New(apperr.CodeMcpUnauthorized, "访问令牌已失效")
	}
	matched.LastUsedAt = now
	return *matched, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
