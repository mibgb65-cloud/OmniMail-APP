package mcpserver

import (
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func (m *Manager) toolSetCalendarCompleted(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		AccountID string `json:"accountId"`
		UID       string `json:"uid"`
		Completed *bool  `json:"completed"`
	}
	if err := decodeStrictJSON(raw, &in, "待办状态参数无效"); err != nil {
		return toolOutcome{}, err
	}
	accID, uid := strings.TrimSpace(in.AccountID), strings.TrimSpace(in.UID)
	if accID == "" || !validInputText(accID, 128) || uid == "" || !validInputText(uid, 4096) || in.Completed == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供有效的 accountId、uid 与 completed（布尔值）")
	}
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[accID]; !ok {
		return toolOutcome{Summary: "尝试更新未授权邮箱的待办状态"}, apperr.New(apperr.CodeMcpForbidden, "指定邮箱不在授权范围内")
	}
	var stamp int64
	if *in.Completed {
		stamp = time.Now().UnixMilli()
	}
	res, err := gctx.execCalendarChange(`UPDATE calendar_events
		SET completed_at=CASE WHEN ?>0 AND completed_at>0 THEN completed_at ELSE ? END
		WHERE account_id=? AND uid=? AND method<>'CANCEL' AND rsvp_status<>'declined'`, stamp, stamp, accID, uid)
	if err != nil {
		return toolOutcome{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return toolOutcome{}, err
	}
	if n == 0 {
		return toolOutcome{}, apperr.New(apperr.CodeNotFound, "日程或待办不存在、已取消或已拒绝，请先调用 list_calendar_events 或 read_business_data(resource=\"todos\") 获取真实 uid 与 accountId")
	}
	if m.bus != nil {
		m.bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{ProfileID: gctx.Session.Meta.ID, AccountID: accID})
	}
	summary := "恢复待办为未完成"
	if *in.Completed {
		summary = "标记待办已完成"
	}
	return toolOutcome{
		Data:    map[string]any{"accountId": accID, "uid": uid, "completed": *in.Completed, "completedAtMs": stamp},
		Summary: summary,
	}, nil
}
