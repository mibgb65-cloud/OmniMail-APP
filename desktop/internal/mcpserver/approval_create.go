package mcpserver

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/outbox"
)

// 将预览、完整版本及执行回执一并提交。同一客户端重试只返回原审批，保留原到期时间。
func requestApproval(g *GuardContext, d outbox.ComposeDraftState, from string) (SendApprovalDTO, bool, error) {
	in := SendApprovalDTO{ClientID: g.Client.ID, ClientName: firstNonEmpty(g.EffectiveClientName, g.Client.Name), DraftID: d.ID, AccountID: d.AccountID, FromEmail: from, To: d.To, Cc: d.Cc, Bcc: d.Bcc, Subject: d.Subject, BodyPreview: d.Body}
	var empty SendApprovalDTO
	db := g.Session.DB
	tx, err := db.Begin()
	if err != nil {
		return empty, false, err
	}
	defer tx.Rollback()
	version := outbox.DraftVersion(d)
	if err = outbox.CheckWorkspaceDraft(tx, d.ID, version); err != nil {
		return empty, false, err
	}
	var client, prior, id string
	err = tx.QueryRow(`SELECT p.id,p.client_id,coalesce(v.version,'') FROM mcp_send_approvals p LEFT JOIN mcp_approval_versions v ON v.approval_id=p.id
 WHERE p.draft_id=? AND p.state='pending_approval' AND p.expires_at>? ORDER BY p.created_at DESC LIMIT 1`, d.ID, time.Now().UnixMilli()).Scan(&id, &client, &prior)
	created := err == sql.ErrNoRows
	if created {
		saved, err := writeApproval(tx, in)
		if err != nil {
			return empty, false, err
		}
		id = saved.ID
		if _, err = tx.Exec(`INSERT INTO mcp_approval_versions(approval_id,version) VALUES(?,?)`, id, version); err != nil {
			return empty, false, err
		}
	} else if err != nil {
		return empty, false, err
	} else if client != in.ClientID || prior != version {
		return empty, false, apperr.New(apperr.CodeInvalidInput, "这封草稿已有待审批请求，请先处理原请求")
	}
	if g.Client.automated && g.InternalLease != nil {
		if _, err = tx.Exec(`INSERT OR IGNORE INTO automation_receipts(run_id,draft,approval) SELECT id,?,? FROM agent_automation_runs WHERE turn_id=? AND turn_id<>''`, d.ID, id, g.InternalLease.AgentTurnID); err != nil {
			return empty, false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return empty, false, err
	}
	apr, err := GetApprovalByID(db, id)
	return apr, created, err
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
