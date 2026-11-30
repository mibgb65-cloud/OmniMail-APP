package mcpserver

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanClientRow(rs rowScanner) (ClientKeyDTO, string, bool) {
	var c ClientKeyDTO
	var hashHex, scopesJ, accsJ string
	var otpInt int
	var revNull, usedNull sql.NullInt64
	err := rs.Scan(
		&c.ID, &c.Name, &c.DetectedClient, &c.Preset, &c.TokenPrefix, &hashHex, &scopesJ, &accsJ,
		&c.SendPolicy, &c.HourlySendLimit, &otpInt, &revNull, &usedNull, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return ClientKeyDTO{}, "", false
	}
	_ = json.Unmarshal([]byte(scopesJ), &c.Scopes)
	_ = json.Unmarshal([]byte(accsJ), &c.AllowedAccountIDs)
	if c.Scopes == nil {
		c.Scopes = []string{}
	}
	if c.AllowedAccountIDs == nil {
		c.AllowedAccountIDs = []string{}
	}
	c.AllowOTPPlaintext = otpInt != 0
	if revNull.Valid {
		c.RevokedAt = revNull.Int64
	}
	if usedNull.Valid {
		c.LastUsedAt = usedNull.Int64
	}
	return c, hashHex, true
}

func getClientByID(db *sql.DB, id string) (ClientKeyDTO, error) {
	row := db.QueryRow(`
		SELECT id, name, COALESCE(detected_client,''), preset, token_prefix, token_hash, scopes_json, allowed_account_ids_json,
		       send_policy, hourly_send_limit, allow_otp_plaintext, revoked_at, last_used_at, created_at, updated_at
		FROM mcp_clients WHERE id=?
	`, id)
	c, _, ok := scanClientRow(row)
	if !ok {
		return ClientKeyDTO{}, apperr.New(apperr.CodeNotFound, "未找到客户端密钥")
	}
	return c, nil
}

func ListActiveClientKeys(db *sql.DB) ([]ClientKeyDTO, error) {
	rows, err := db.Query(`
		SELECT id, name, COALESCE(detected_client,''), preset, token_prefix, token_hash, scopes_json, allowed_account_ids_json,
		       send_policy, hourly_send_limit, allow_otp_plaintext, revoked_at, last_used_at, created_at, updated_at
		FROM mcp_clients WHERE revoked_at IS NULL ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ClientKeyDTO, 0)
	for rows.Next() {
		if c, _, ok := scanClientRow(rows); ok {
			out = append(out, c)
		}
	}
	return out, nil
}

func InsertSendApproval(db *sql.DB, in SendApprovalDTO) (SendApprovalDTO, error) {
	now := time.Now().UnixMilli()
	if in.ID == "" {
		b := make([]byte, 5)
		_, _ = rand.Read(b)
		in.ID = fmt.Sprintf("mcpapr-%d-%s", now, hex.EncodeToString(b))
	}
	if in.CreatedAt <= 0 {
		in.CreatedAt = now
	}
	if in.ExpiresAt <= 0 {
		in.ExpiresAt = in.CreatedAt + 10*60*1000
	}
	in.State = ApprovalPending
	in.BodyPreview = truncatePreviewRunes(in.BodyPreview, 360)
	toJ, _ := json.Marshal(nonNilSlice(in.To))
	ccJ, _ := json.Marshal(nonNilSlice(in.Cc))
	bccJ, _ := json.Marshal(nonNilSlice(in.Bcc))
	_, err := db.Exec(`
		INSERT INTO mcp_send_approvals (
			id, client_id, client_name, draft_id, account_id, from_email,
			to_json, cc_json, bcc_json, subject, body_preview, state, outbox_job_id, created_at, expires_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?)
	`, in.ID, in.ClientID, in.ClientName, in.DraftID, in.AccountID, in.FromEmail,
		string(toJ), string(ccJ), string(bccJ), in.Subject, in.BodyPreview, in.State, in.CreatedAt, in.ExpiresAt)
	if err != nil {
		return SendApprovalDTO{}, err
	}
	return GetApprovalByID(db, in.ID)
}

func ExpireOverdueApprovals(db *sql.DB, nowMs int64) ([]string, error) {
	rows, err := db.Query(`SELECT id FROM mcp_send_approvals WHERE state=? AND expires_at<=?`, ApprovalPending, nowMs)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	_ = rows.Close()
	if len(ids) == 0 {
		return nil, nil
	}
	_, _ = db.Exec(`UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE state=? AND expires_at<=?`,
		ApprovalExpired, nowMs, ApprovalPending, nowMs)
	return ids, nil
}

func ListPendingApprovals(db *sql.DB) ([]SendApprovalDTO, error) {
	_, _ = ExpireOverdueApprovals(db, time.Now().UnixMilli())
	rows, err := db.Query(`
		SELECT p.id, p.client_id, p.client_name, COALESCE(c.preset, 'generic'),
		       p.draft_id, p.account_id, p.from_email, COALESCE(a.provider_label, ''),
		       p.to_json, p.cc_json, p.bcc_json, p.subject, p.body_preview,
		       p.state, p.outbox_job_id, p.created_at, p.expires_at, p.resolved_at
		FROM mcp_send_approvals p
		LEFT JOIN mcp_clients c ON c.id = p.client_id
		LEFT JOIN accounts a ON a.id = p.account_id
		WHERE p.state = ? ORDER BY p.created_at DESC
	`, ApprovalPending)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]SendApprovalDTO, 0)
	for rows.Next() {
		if d, ok := scanApprovalRow(rows); ok {
			out = append(out, d)
		}
	}
	return out, nil
}

func GetApprovalByID(db *sql.DB, id string) (SendApprovalDTO, error) {
	_, _ = ExpireOverdueApprovals(db, time.Now().UnixMilli())
	row := db.QueryRow(`
		SELECT p.id, p.client_id, p.client_name, COALESCE(c.preset, 'generic'),
		       p.draft_id, p.account_id, p.from_email, COALESCE(a.provider_label, ''),
		       p.to_json, p.cc_json, p.bcc_json, p.subject, p.body_preview,
		       p.state, p.outbox_job_id, p.created_at, p.expires_at, p.resolved_at
		FROM mcp_send_approvals p
		LEFT JOIN mcp_clients c ON c.id = p.client_id
		LEFT JOIN accounts a ON a.id = p.account_id
		WHERE p.id = ?
	`, strings.TrimSpace(id))
	d, ok := scanApprovalRow(row)
	if !ok {
		return SendApprovalDTO{}, apperr.New(apperr.CodeNotFound, "未找到对应的发信审批请求")
	}
	return d, nil
}

func scanApprovalRow(rs rowScanner) (SendApprovalDTO, bool) {
	var d SendApprovalDTO
	var toJ, ccJ, bccJ string
	var resNull sql.NullInt64
	if err := rs.Scan(
		&d.ID, &d.ClientID, &d.ClientName, &d.ClientPreset,
		&d.DraftID, &d.AccountID, &d.FromEmail, &d.ProviderLabel,
		&toJ, &ccJ, &bccJ, &d.Subject, &d.BodyPreview,
		&d.State, &d.OutboxJobID, &d.CreatedAt, &d.ExpiresAt, &resNull,
	); err != nil {
		return SendApprovalDTO{}, false
	}
	_ = json.Unmarshal([]byte(toJ), &d.To)
	_ = json.Unmarshal([]byte(ccJ), &d.Cc)
	_ = json.Unmarshal([]byte(bccJ), &d.Bcc)
	d.To, d.Cc, d.Bcc = nonNilSlice(d.To), nonNilSlice(d.Cc), nonNilSlice(d.Bcc)
	if resNull.Valid {
		d.ResolvedAt = resNull.Int64
	}
	return d, true
}
