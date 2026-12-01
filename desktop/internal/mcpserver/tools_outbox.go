package mcpserver

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

func (m *Manager) toolGetOutboxStatus(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ApprovalID  string `json:"approvalId"`
		OutboxJobID string `json:"outboxJobId"`
		JobID       string `json:"jobId"`
	}
	_ = json.Unmarshal(raw, &in)
	aprID := strings.TrimSpace(in.ApprovalID)
	jobID := firstNonEmpty(in.OutboxJobID, in.JobID)
	if aprID == "" && jobID == "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供 approvalId 或 outboxJobId")
	}

	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}

	if aprID != "" {
		apr, err := GetApprovalByID(gctx.Session.DB, aprID)
		if err != nil {
			return toolOutcome{}, err
		}
		if apr.ClientID != gctx.Client.ID {
			return toolOutcome{Summary: "越权查询其他客户端审批单"}, apperr.New(apperr.CodeMcpForbidden, "无权访问该审批请求")
		}
		res := map[string]any{
			"approvalId": apr.ID,
			"draftId":    apr.DraftID,
			"state":      apr.State,
			"expiresAt":  apr.ExpiresAt,
			"resolvedAt": apr.ResolvedAt,
		}
		if apr.OutboxJobID != "" {
			res["outboxJobId"] = apr.OutboxJobID
			if jb, jErr := queryOutboxJobBrief(gctx.Session.DB, apr.OutboxJobID); jErr == nil {
				res["outboxState"] = jb.State
				res["undoUntil"] = jb.NotBeforeAt
				res["lastError"] = jb.LastError
			}
		}
		return toolOutcome{
			Data: res, Summary: "查询发信审批状态 · " + apr.State, ApprovalID: apr.ID, DraftID: apr.DraftID,
		}, nil
	}

	jb, err := queryOutboxJobBrief(gctx.Session.DB, jobID)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[jb.AccountID]; !ok {
		return toolOutcome{Summary: "越权查询未授权账号发件状态"}, apperr.New(apperr.CodeMcpForbidden, "无权访问该发件队列任务")
	}
	return toolOutcome{
		Data: map[string]any{
			"outboxJobId": jb.ID,
			"draftId":     jb.DraftID,
			"state":       jb.State,
			"undoUntil":   jb.NotBeforeAt,
			"lastError":   jb.LastError,
			"updatedAt":   jb.UpdatedAt,
		},
		Summary: "查询队列任务状态 · " + jb.State, DraftID: jb.DraftID,
	}, nil
}

func (m *Manager) toolCancelOutboxJob(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ApprovalID  string `json:"approvalId"`
		OutboxJobID string `json:"outboxJobId"`
		JobID       string `json:"jobId"`
	}
	_ = json.Unmarshal(raw, &in)
	aprID := strings.TrimSpace(in.ApprovalID)
	jobID := firstNonEmpty(in.OutboxJobID, in.JobID)
	if aprID == "" && jobID == "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供 approvalId 或 outboxJobId")
	}

	if aprID != "" {
		apr, err := GetApprovalByID(gctx.Session.DB, aprID)
		if err != nil {
			return toolOutcome{}, err
		}
		if apr.ClientID != gctx.Client.ID {
			return toolOutcome{Summary: "越权取消其他客户端审批单"}, apperr.New(apperr.CodeMcpForbidden, "无权取消该审批请求")
		}
		if apr.State == ApprovalApproved && apr.OutboxJobID != "" {
			jobID = apr.OutboxJobID
		} else if apr.State == ApprovalPending {
			now := time.Now().UnixMilli()
			res, err := gctx.Session.DB.Exec(`
				UPDATE mcp_send_approvals SET state=?, resolved_at=? WHERE id=? AND state=?
			`, ApprovalRejected, now, apr.ID, ApprovalPending)
			if err != nil {
				return toolOutcome{}, err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return toolOutcome{}, apperr.New(apperr.CodeMcpApprovalExpired, "审批单已被处理或已超时过期")
			}
			m.emitApprovalUpdated(apr.ID, apr.DraftID, ApprovalRejected, "")
			m.emitStatusChanged()
			return toolOutcome{
				Data:       map[string]any{"canceled": true, "approvalId": apr.ID, "state": ApprovalRejected},
				Summary:    "主动撤回待审批发信请求",
				ApprovalID: apr.ID,
				DraftID:    apr.DraftID,
			}, nil
		} else {
			return toolOutcome{}, apperr.New(apperr.CodeMcpApprovalExpired, "当前审批状态不可取消: "+apr.State)
		}
	}

	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	jb, err := queryOutboxJobBrief(gctx.Session.DB, jobID)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[jb.AccountID]; !ok {
		return toolOutcome{Summary: "越权取消未授权账号队列任务"}, apperr.New(apperr.CodeMcpForbidden, "无权取消该发件队列任务")
	}
	if _, err := m.scheduler.UndoSend(gctx.Session, jb.ID); err != nil {
		return toolOutcome{DraftID: jb.DraftID}, err
	}
	return toolOutcome{
		Data:    map[string]any{"canceled": true, "outboxJobId": jb.ID, "draftId": jb.DraftID},
		Summary: "撤回待发队列任务并还原为草稿",
		DraftID: jb.DraftID,
	}, nil
}

type outboxJobBrief struct {
	ID, AccountID, DraftID, State, LastError string
	NotBeforeAt, UpdatedAt                   int64
}

func queryOutboxJobBrief(db *sql.DB, jobID string) (outboxJobBrief, error) {
	var jb outboxJobBrief
	err := db.QueryRow(`
		SELECT id, account_id, draft_id, state, not_before_at, last_error, updated_at
		FROM outbox_jobs WHERE id = ?
	`, strings.TrimSpace(jobID)).Scan(
		&jb.ID, &jb.AccountID, &jb.DraftID, &jb.State, &jb.NotBeforeAt, &jb.LastError, &jb.UpdatedAt,
	)
	if err != nil {
		return outboxJobBrief{}, apperr.New(apperr.CodeNotFound, "未找到对应的发件队列任务")
	}
	return jb, nil
}
