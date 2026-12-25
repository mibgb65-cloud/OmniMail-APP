package mcpserver

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/omniagent"
)

// 把隐式目标邮箱固定到审批的操作。带编号的修改只能作用于原日程。
func omniCalendarArgs(g *GuardContext, call omniagent.WorkspaceCall) (json.RawMessage, error) {
	var args map[string]any
	if json.Unmarshal(call.Args, &args) != nil || args == nil {
		return nil, omniagent.ErrScope
	}
	list, allowed, err := resolveAllowedRegularAccounts(g)
	if err != nil {
		return nil, err
	}
	account := strings.TrimSpace(strField(args, "accountId"))
	uid := strings.TrimSpace(strField(args, "uid"))
	if account == "" && len(list) > 0 {
		account = list[0].ID
	}
	if _, ok := allowed[account]; !ok {
		return nil, omniagent.ErrScope
	}
	args["accountId"] = account
	if uid == "" {
		if call.Name != "upsert_calendar_event" {
			return nil, omniagent.ErrScope
		}
		delete(args, "uid")
		return json.Marshal(args)
	}
	current, err := readOmniCalendar(g.Session.DB, account, uid)
	if err != nil {
		return nil, err
	}
	g.omniCalendar = &current
	args["uid"] = uid
	if call.Name == "upsert_calendar_event" {
		// 只改标题或时间时，保留用户之前设置的可选信息。显式空字符串代表清空字段。
		defaults := map[string]any{
			"location": current.Location, "timezone": current.Timezone, "isAllDay": current.AllDay,
			"meetingLink": current.Link, "description": current.Description,
		}
		for field, value := range defaults {
			if _, ok := args[field]; !ok {
				args[field] = value
			}
		}
		if args["startAtMs"] == nil && args["startTime"] == nil {
			args["startAtMs"] = current.Start
		}
		if args["endAtMs"] == nil && args["endTime"] == nil {
			args["endAtMs"] = current.End
		}
	}
	return json.Marshal(args)
}

type omniCalendarGuard struct {
	Account, UID, MailID, Title, Location, Timezone, Link, Description string
	Method, RSVP                                                       string
	Start, End, Updated, Completed                                     int64
	AllDay                                                             bool
}

func (event omniCalendarGuard) version() string {
	raw, _ := json.Marshal(event)
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func readOmniCalendar(db messageQuerier, account, uid string) (omniCalendarGuard, error) {
	event := omniCalendarGuard{Account: account, UID: uid}
	err := db.QueryRow(`SELECT message_id,title,location,timezone,meeting_link,description,
  method,rsvp_status,start_at,end_at,updated_at,completed_at,is_all_day
  FROM calendar_events WHERE account_id=? AND uid=?`, account, uid).Scan(
		&event.MailID, &event.Title, &event.Location, &event.Timezone, &event.Link, &event.Description,
		&event.Method, &event.RSVP, &event.Start, &event.End, &event.Updated, &event.Completed, &event.AllDay,
	)
	if err != nil || event.MailID != "" && classifyStoredMessage(db, event.MailID, false).Tier != ai.SensitiveNone {
		return event, omniagent.ErrScope
	}
	return event, nil
}

// 确认之后对象可能被同步修改或移除，版本和关联邮件权限必须与实际写入共用事务。
func (g *GuardContext) execCalendarChange(query string, args ...any) (sql.Result, error) {
	expected := g.omniCalendar
	if expected == nil {
		return g.Session.DB.ExecContext(g.context(), query, args...)
	}
	tx, err := g.Session.DB.BeginTx(g.context(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	current, err := readOmniCalendar(tx, expected.Account, expected.UID)
	if err != nil || current != *expected {
		return nil, omniagent.ErrScope
	}
	result, err := tx.ExecContext(g.context(), query, args...)
	if err != nil {
		return nil, err
	}
	return result, tx.Commit()
}
