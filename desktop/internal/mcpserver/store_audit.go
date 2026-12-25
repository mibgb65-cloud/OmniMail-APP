package mcpserver

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

func AppendAuditLog(db *sql.DB, in AuditLogDTO) (AuditLogDTO, error) {
	now := time.Now().UnixMilli()
	if in.ID == "" {
		b := make([]byte, 5)
		_, _ = rand.Read(b)
		in.ID = fmt.Sprintf("mcplog-%d-%s", now, hex.EncodeToString(b))
	}
	if in.CreatedAt <= 0 {
		in.CreatedAt = now
	}
	in.TargetSummary = truncatePreviewRunes(strings.TrimSpace(in.TargetSummary), 240)
	_, err := db.Exec(`
		INSERT INTO mcp_audit_logs (
			id, client_id, client_name, tool_name, target_summary,
			status, error_code, draft_id, approval_id, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, in.ID, in.ClientID, in.ClientName, in.ToolName, in.TargetSummary,
		in.Status, in.ErrorCode, in.DraftID, in.ApprovalID, in.CreatedAt)
	if err != nil {
		return AuditLogDTO{}, err
	}
	// 自动清理超过 500 条的历史审计记录
	_, _ = db.Exec(`
		DELETE FROM mcp_audit_logs
		WHERE id NOT IN (
			SELECT id FROM mcp_audit_logs ORDER BY created_at DESC, rowid DESC LIMIT 500
		)
	`)
	return in, nil
}

func ListAuditLogs(db *sql.DB, filter AuditFilter) ([]AuditLogDTO, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 80
	} else if limit > 500 {
		limit = 500
	}
	cat := strings.ToLower(strings.TrimSpace(filter.Category))
	where := ""
	switch cat {
	case "pending_approval":
		where = " WHERE status = 'pending_approval'"
	case "blocked":
		where = " WHERE status IN ('blocked_sensitive', 'denied', 'redacted')"
	}
	rows, err := db.Query(`
		SELECT id, client_id, client_name, tool_name, target_summary,
		       status, error_code, draft_id, approval_id, created_at
		FROM mcp_audit_logs`+where+`
		ORDER BY created_at DESC, rowid DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AuditLogDTO, 0)
	for rows.Next() {
		var item AuditLogDTO
		if err := rows.Scan(
			&item.ID, &item.ClientID, &item.ClientName, &item.ToolName, &item.TargetSummary,
			&item.Status, &item.ErrorCode, &item.DraftID, &item.ApprovalID, &item.CreatedAt,
		); err == nil {
			item.InternalAgent = strings.HasPrefix(item.ClientID, internalClientPrefix)
			out = append(out, item)
		}
	}
	return out, nil
}

func ClearAuditLogs(db *sql.DB) error {
	_, err := db.Exec(`DELETE FROM mcp_audit_logs`)
	return err
}

func CountClientDirectSendsSince(db *sql.DB, clientID string, sinceUnixMs int64) int {
	var count int
	_ = db.QueryRow(`
		SELECT COUNT(1) FROM mcp_audit_logs
		WHERE client_id = ? AND tool_name = 'send_draft' AND status = 'allowed' AND approval_id = '' AND created_at >= ?
	`, clientID, sinceUnixMs).Scan(&count)
	return count
}

func QueryDashboardCounts(db *sql.DB, now time.Time) (activeClients, todayCalls, pendingApprovals, hardBlockedToday, guardedTotal int) {
	_, _ = ExpireOverdueApprovals(db, now.UnixMilli())
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli()
	_ = db.QueryRow(`SELECT COUNT(1) FROM mcp_clients WHERE revoked_at IS NULL`).Scan(&activeClients)
	_ = db.QueryRow(`SELECT COUNT(1) FROM mcp_audit_logs WHERE created_at >= ?`, dayStart).Scan(&todayCalls)
	_ = db.QueryRow(`SELECT COUNT(1) FROM mcp_send_approvals WHERE state = ?`, ApprovalPending).Scan(&pendingApprovals)
	_ = db.QueryRow(`SELECT COUNT(1) FROM mcp_audit_logs WHERE status = ? AND created_at >= ?`, AuditBlockedSensitive, dayStart).Scan(&hardBlockedToday)
	_ = db.QueryRow(`SELECT COUNT(1) FROM mcp_audit_logs WHERE status IN ('blocked_sensitive', 'denied', 'redacted')`).Scan(&guardedTotal)
	return
}

func truncatePreviewRunes(s string, maxRunes int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxRunes {
		return string(r)
	}
	return string(r[:maxRunes]) + "…"
}

func nonNilSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
