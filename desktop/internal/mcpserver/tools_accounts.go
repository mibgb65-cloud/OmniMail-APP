package mcpserver

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/accounts"
	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

func resolveAllowedRegularAccounts(gctx *GuardContext) ([]accounts.EmailAccountDTO, map[string]accounts.EmailAccountDTO, error) {
	return resolveAccounts(gctx, true)
}

func resolveReadableAccounts(gctx *GuardContext) ([]accounts.EmailAccountDTO, map[string]accounts.EmailAccountDTO, error) {
	return resolveAccounts(gctx, !internalAgentRead(gctx))
}

func resolveAccounts(gctx *GuardContext, regularOnly bool) ([]accounts.EmailAccountDTO, map[string]accounts.EmailAccountDTO, error) {
	all, err := accounts.List(gctx.Session.DB, gctx.Session.Vault)
	if err != nil {
		return nil, nil, err
	}
	allowedMap := make(map[string]accounts.EmailAccountDTO)
	out := make([]accounts.EmailAccountDTO, 0, len(all))
	for _, a := range all {
		if (regularOnly && !isRegularMailAccount(a.Provider, a.Email)) || !clientAllowsAccount(gctx.Client, a.ID) {
			continue
		}
		allowedMap[a.ID] = a
		out = append(out, a)
	}
	return out, allowedMap, nil
}

func (m *Manager) toolListAccounts(gctx *GuardContext, _ json.RawMessage) (toolOutcome, error) {
	list, _, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	type item struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Provider    string `json:"provider"`
		SendMode    string `json:"sendMode"`
		CanSend     bool   `json:"canSend"`
	}
	items := make([]item, 0, len(list))
	for _, a := range list {
		items = append(items, item{
			ID: a.ID, Email: a.Email, DisplayName: a.Name, Provider: a.Provider,
			SendMode: string(a.SendMode), CanSend: a.SendMode != accounts.SendReceiveOnly && canCallTool(gctx.Client, ScopeSendMail),
		})
	}
	return toolOutcome{Data: map[string]any{"accounts": items}, Summary: fmt.Sprintf("读取允许邮箱列表（%d 个账号）", len(items))}, nil
}

func (m *Manager) toolListFolders(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		AccountID string `json:"accountId"`
	}
	_ = json.Unmarshal(raw, &in)
	list, allowedMap, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if accID := strings.TrimSpace(in.AccountID); accID != "" {
		if _, ok := allowedMap[accID]; !ok {
			return toolOutcome{Summary: "访问了未授权的邮箱文件夹"}, apperr.New(apperr.CodeMcpForbidden, "该邮箱不在密钥允许范围内")
		}
		fc, err := search.GetFolderCounts(gctx.Session.DB, accID)
		return toolOutcome{Data: fc, Summary: "读取指定邮箱文件夹计数"}, err
	}
	merged := search.FolderCounts{Counts: map[string]int{}, Totals: map[string]int{}, Labels: map[string]int{}}
	for _, a := range list {
		if fc, fErr := search.GetFolderCounts(gctx.Session.DB, a.ID); fErr == nil {
			for k, v := range fc.Counts {
				merged.Counts[k] += v
			}
			for k, v := range fc.Totals {
				merged.Totals[k] += v
			}
		}
	}
	return toolOutcome{Data: merged, Summary: "读取授权账号合并文件夹计数"}, nil
}

func classifyMessageByID(db *sql.DB, msgID string) ai.SensitiveClassification {
	return classifyStoredMessage(db, msgID, false)
}

type messageQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}

func classifyStoredMessage(db messageQuerier, msgID string, allFolders bool) ai.SensitiveClassification {
	var folder, subj, body, snippet, headers, secJ string
	var blocked int
	if db.QueryRow(`SELECT folder, subject, body_text, snippet, raw_headers, security_json, ai_blocked FROM messages WHERE id = ?`,
		msgID).Scan(&folder, &subj, &body, &snippet, &headers, &secJ, &blocked) != nil {
		return ai.SensitiveClassification{Tier: ai.SensitiveHard, Reason: "无法确认邮件的敏感状态"}
	}
	// 文件夹只决定业务归类，账户凭据与显式禁读标记仍由内容守卫识别。
	if allFolders {
		folder = ""
	}
	return ai.ClassifySensitiveMail(folder, subj, body, snippet, headers, secJ, blocked != 0)
}
