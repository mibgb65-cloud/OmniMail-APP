package mcpserver

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

func InsertSendApproval(db *sql.DB, in SendApprovalDTO) (SendApprovalDTO, error) {
	saved, err := writeApproval(db, in)
	if err != nil {
		return SendApprovalDTO{}, err
	}
	return GetApprovalByID(db, saved.ID)
}

func writeApproval(db interface {
	Exec(string, ...any) (sql.Result, error)
}, in SendApprovalDTO) (SendApprovalDTO, error) {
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
	if in.ClientID != internalClientPrefix+"omni" {
		in.BodyPreview = truncatePreviewRunes(in.BodyPreview, 360)
	}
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
	return in, nil
}
