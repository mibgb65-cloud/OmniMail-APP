package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/oauth"
	"omnimail/internal/syncer"
)

func (m *Manager) SetMailTokenManager(tokens *oauth.TokenManager) {
	m.mu.Lock()
	m.mailTokens = tokens
	m.mu.Unlock()
}

func (m *Manager) toolListAttachments(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var input struct {
		readPageInput
		MailID    string `json:"mailId"`
		AccountID string `json:"accountId"`
		Query     string `json:"query"`
	}
	if json.Unmarshal(raw, &input) != nil || !validInputText(input.MailID, 128) || !validInputText(input.AccountID, 128) || !validInputText(input.Query, 256) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "附件检索参数无效")
	}
	_, allowed, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	where, args := []string{"1=1"}, []any{}
	var ids []any
	for id := range allowed {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return toolOutcome{Data: map[string]any{"items": []any{}, "nextCursor": "", "hasMore": false}, Summary: "检索附件 · 0 项"}, nil
	}
	where = append(where, "m.account_id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+")")
	args = append(args, ids...)
	for _, filter := range []struct{ column, value string }{{"r.message_id", input.MailID}, {"m.account_id", input.AccountID}} {
		if filter.value != "" {
			where = append(where, filter.column+"=?")
			args = append(args, filter.value)
		}
	}
	if input.Query != "" {
		where = append(where, "r.filename LIKE ? ESCAPE '\\'")
		args = append(args, "%"+escapeLike(input.Query)+"%")
	}
	data, err := readRowsPage(gctx.context(), gctx.Session.DB, "attachments", "attachments r JOIN messages m ON m.id=r.message_id",
		"r.id,r.message_id AS mailId,m.account_id AS accountId,r.filename AS name,r.mime_type AS mimeType,r.size_bytes AS sizeBytes,r.is_inline AS isInline,r.content_id AS contentId,r.status",
		strings.Join(where, " AND "), args, input.readPageInput)
	if err != nil {
		return toolOutcome{}, err
	}
	items := data["items"].([]map[string]any)
	if !internalAgentRead(gctx) {
		for i, item := range items {
			if classifyReadableMessage(gctx, item["mailId"].(string)).Tier == ai.SensitiveHard {
				items[i] = map[string]any{"blocked": true}
			}
		}
	}
	return toolOutcome{Data: data, Summary: fmt.Sprintf("检索附件 · %d 项", len(items))}, nil
}

func (m *Manager) toolReadAttachment(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	input, err := parseMaterialInput(raw)
	if err != nil {
		return toolOutcome{}, err
	}
	if input.AttachmentID == "" || !validInputText(input.AttachmentID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "缺少有效的附件 ID")
	}
	var mailID, accountID, name, mediaType string
	err = gctx.Session.DB.QueryRowContext(gctx.context(), `SELECT a.message_id,m.account_id,a.filename,a.mime_type FROM attachments a JOIN messages m ON m.id=a.message_id WHERE a.id=?`, input.AttachmentID).Scan(&mailID, &accountID, &name, &mediaType)
	if err != nil {
		return toolOutcome{}, apperr.New(apperr.CodeNotFound, "找不到可读取的附件")
	}
	_, allowed, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowed[accountID]; !ok {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "该附件所属邮箱未授权")
	}
	if classification := classifyReadableMessage(gctx, mailID); classification.Tier == ai.SensitiveHard || (classification.Tier == ai.SensitiveSoft && !allowAllMailFolders(gctx)) {
		return toolOutcome{}, apperr.New(apperr.CodeMcpSensitiveBlocked, "该邮件附件受敏感内容保护")
	}
	m.mu.Lock()
	tokens := m.mailTokens
	m.mu.Unlock()
	if tokens == nil {
		tokens = oauth.NewTokenManager()
	}
	ctx, cancel := context.WithTimeout(gctx.context(), 2*time.Minute)
	defer cancel()
	sess := gctx.Session
	if _, err := syncer.DownloadAttachment(ctx, sess.DB, sess.Vault, sess.Blobs, tokens, m.bus, input.AttachmentID, 0); err != nil {
		return toolOutcome{}, err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	defer sess.Blobs.EnforceAttachmentLimit(sess.DB, int64(settings.AttachmentCacheLimitGb*1024*1024*1024))
	var sha string
	if err := sess.DB.QueryRowContext(ctx, `SELECT blob_sha256 FROM attachments WHERE id=? AND message_id=?`, input.AttachmentID, mailID).Scan(&sha); err != nil {
		return toolOutcome{}, err
	}
	path, err := sess.Blobs.AttachmentPath(sha)
	if err != nil {
		return toolOutcome{}, err
	}
	source, err := os.Open(path)
	if err != nil {
		return toolOutcome{}, err
	}
	defer source.Close()
	result, err := readMaterialFile(gctx, name, mediaType, source, input)
	if err != nil {
		return toolOutcome{}, err
	}
	result.Data["attachmentId"], result.Data["mailId"] = input.AttachmentID, mailID
	return toolOutcome{Data: result, Summary: "读取附件内容 · " + fmt.Sprint(result.Data["kind"])}, nil
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(value)
}
