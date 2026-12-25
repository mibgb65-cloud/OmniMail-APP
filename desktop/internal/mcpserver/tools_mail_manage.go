package mcpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/followup"
	"omnimail/internal/mailfolders"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
)

func decodeStrictJSON(raw json.RawMessage, dst any, errMsg string) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		return apperr.New(apperr.CodeInvalidInput, errMsg)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.New(apperr.CodeInvalidInput, errMsg+"（请检查参数名与类型，不要传入未定义字段）")
	}
	return nil
}

func (m *Manager) toolUpdateMessages(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		MailIDs        []string `json:"mailIds"`
		Read           *bool    `json:"read"`
		Starred        *bool    `json:"starred"`
		MoveToFolder   string   `json:"moveToFolder"`
		AddLabelIDs    []string `json:"addLabelIds"`
		RemoveLabelIDs []string `json:"removeLabelIds"`
		SnoozeUntilMs  *int64   `json:"snoozeUntilMs"`
	}
	if err := decodeStrictJSON(raw, &in, "整理邮件参数无效"); err != nil {
		return toolOutcome{}, err
	}
	if len(in.MailIDs) == 0 || len(in.MailIDs) > 50 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "mailIds 数量须在 1 至 50 之间")
	}
	targetFolder := strings.TrimSpace(in.MoveToFolder)
	if in.Read == nil && in.Starred == nil && targetFolder == "" && len(in.AddLabelIDs) == 0 && len(in.RemoveLabelIDs) == 0 && in.SnoozeUntilMs == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请至少指定一项整理操作（read、starred、moveToFolder、addLabelIds、removeLabelIds 或 snoozeUntilMs）")
	}
	if targetFolder != "" && !mailfolders.IsStandardTarget(targetFolder) && !mailfolders.IsCustom(targetFolder) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "moveToFolder 仅支持 inbox、archive、trash、spam 或由 read_business_data(resource=\"imap_folders\") 返回的 imap:... 标识")
	}
	if in.SnoozeUntilMs != nil && (*in.SnoozeUntilMs < 0 || (*in.SnoozeUntilMs > 0 && (*in.SnoozeUntilMs <= time.Now().UnixMilli() || *in.SnoozeUntilMs >= 253402300800000))) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "snoozeUntilMs 须为 0（取消推迟）或未来的 Unix 毫秒时间戳")
	}

	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	// 目标权限、各项修改和远端同步队列使用同一快照，任一项失败则整批撤销。
	tx, err := gctx.Session.DB.BeginTx(gctx.context(), nil)
	if err != nil {
		return toolOutcome{}, err
	}
	defer tx.Rollback()
	mailIDs := make([]string, 0, len(in.MailIDs))
	seen := make(map[string]bool, len(in.MailIDs))
	affectedAccs := make(map[string]bool)
	for _, rawID := range in.MailIDs {
		id := strings.TrimSpace(rawID)
		if id == "" || !validInputText(id, 128) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "mailIds 包含无效的邮件 ID")
		}
		if seen[id] {
			continue
		}
		var accID string
		if tx.QueryRow(`SELECT account_id FROM messages WHERE id = ?`, id).Scan(&accID) != nil {
			return toolOutcome{}, apperr.New(apperr.CodeNotFound, "找不到邮件 ID："+id+"（请先通过 search_messages 获取真实 ID）")
		}
		if _, ok := allowedMap[accID]; !ok {
			return toolOutcome{Summary: "尝试整理未授权邮箱的邮件"}, apperr.New(apperr.CodeMcpForbidden, "邮件所属邮箱不在授权范围内："+id)
		}
		if !allowAllMailFolders(gctx) && classifyStoredMessage(tx, id, false).Tier == ai.SensitiveHard {
			return toolOutcome{Summary: "受保护邮件禁止整理"}, apperr.New(apperr.CodeMcpSensitiveBlocked, "高风险、垃圾邮件或回收站中的邮件受敏感保护，禁止操作")
		}
		seen[id] = true
		mailIDs = append(mailIDs, id)
		affectedAccs[accID] = true
	}

	for _, lid := range in.AddLabelIDs {
		var exists int
		if !validInputText(lid, 128) || tx.QueryRow(`SELECT COUNT(1) FROM labels WHERE id = ?`, strings.TrimSpace(lid)).Scan(&exists) != nil || exists == 0 {
			return toolOutcome{}, apperr.New(apperr.CodeNotFound, "标签 ID 不存在："+lid+"（请先用 read_business_data(resource=\"labels\") 查看或调用 upsert_label 创建）")
		}
	}

	actions := []string{}
	if in.Read != nil {
		_, err := syncer.MarkReadTx(tx, mailIDs, *in.Read)
		if err != nil {
			return toolOutcome{}, err
		}
		if *in.Read {
			actions = append(actions, "mark_read")
		} else {
			actions = append(actions, "mark_unread")
		}
	}
	if in.Starred != nil {
		_, err := syncer.SetStarTx(tx, mailIDs, *in.Starred)
		if err != nil {
			return toolOutcome{}, err
		}
		if *in.Starred {
			actions = append(actions, "star")
		} else {
			actions = append(actions, "unstar")
		}
	}
	if targetFolder != "" {
		_, err := syncer.MoveMessagesTx(tx, mailIDs, targetFolder)
		if err != nil {
			return toolOutcome{}, err
		}
		actions = append(actions, "move:"+targetFolder)
	}
	if len(in.AddLabelIDs) > 0 || len(in.RemoveLabelIDs) > 0 {
		if err := search.ApplyLabelsTx(tx, mailIDs, in.AddLabelIDs, in.RemoveLabelIDs); err != nil {
			return toolOutcome{}, err
		}
		actions = append(actions, "labels")
	}
	if in.SnoozeUntilMs != nil {
		if err := syncer.SnoozeTx(tx, mailIDs, *in.SnoozeUntilMs); err != nil {
			return toolOutcome{}, err
		}
		actions = append(actions, "snooze")
	}

	if err := tx.Commit(); err != nil {
		return toolOutcome{}, err
	}
	m.emitDraftMailDelta(gctx, "")
	for accID := range affectedAccs {
		m.kickSync(accID)
	}
	return toolOutcome{
		Data:    map[string]any{"updatedCount": len(mailIDs), "mailIds": mailIDs, "actionsApplied": actions},
		Summary: fmt.Sprintf("整理 %d 封邮件 · %s", len(mailIDs), strings.Join(actions, ", ")),
	}, nil
}

func (m *Manager) toolSetReplyReminder(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		MailID string `json:"mailId"`
		Days   *int   `json:"days"`
	}
	if err := decodeStrictJSON(raw, &in, "未回复提醒参数无效"); err != nil {
		return toolOutcome{}, err
	}
	mailID := strings.TrimSpace(in.MailID)
	if mailID == "" || !validInputText(mailID, 128) || in.Days == nil || *in.Days < 0 || *in.Days > 365 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供有效的 mailId 和 days（0 表示取消提醒，1 至 365 表示提醒天数）")
	}
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	var accID string
	if gctx.Session.DB.QueryRow(`SELECT account_id FROM messages WHERE id = ?`, mailID).Scan(&accID) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeNotFound, "找不到对应的邮件")
	}
	if _, ok := allowedMap[accID]; !ok {
		return toolOutcome{Summary: "尝试为未授权邮箱邮件设置提醒"}, apperr.New(apperr.CodeMcpForbidden, "该邮件所属邮箱不在授权范围内")
	}
	if !allowAllMailFolders(gctx) && classifyReadableMessage(gctx, mailID).Tier == ai.SensitiveHard {
		return toolOutcome{Summary: "受保护邮件禁止设置提醒"}, apperr.New(apperr.CodeMcpSensitiveBlocked, "受敏感保护的邮件禁止设置提醒")
	}
	now := time.Now()
	if err := followup.Set(gctx.context(), gctx.Session.DB, accID, mailID, *in.Days, now); err != nil {
		return toolOutcome{}, err
	}
	if m.bus != nil {
		m.bus.Emit(events.ReplyReminder, followup.Due{ProfileID: gctx.Session.Meta.ID, AccountID: accID, MailID: mailID})
	}
	dueAt := int64(0)
	summary := "取消未回复跟进提醒"
	if *in.Days > 0 {
		dueAt = now.AddDate(0, 0, *in.Days).UnixMilli()
		summary = fmt.Sprintf("设置 %d 天后未回复跟进提醒", *in.Days)
	}
	return toolOutcome{
		Data:    map[string]any{"mailId": mailID, "accountId": accID, "days": *in.Days, "dueAtMs": dueAt},
		Summary: summary,
	}, nil
}
