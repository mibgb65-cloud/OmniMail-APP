package automation

import (
	"context"
	"crypto/rand"
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/followup"
	"omnimail/internal/mailfolders"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
)

func (w *Workflow) filingTarget() string {
	for i := len(w.Actions) - 1; i >= 0; i-- {
		switch a := w.Actions[i]; a.Type {
		case "archive":
			return "archive"
		case "move":
			return a.Target
		}
	}
	return ""
}

func (j *Job) checkMail(tx *sql.Tx, m conditions.Message) (bool, error) {
	ok, err := currentMail(tx, m, j.Workflow, j.Event)
	if ok && err == nil && j.filesIncoming(m) {
		j.FiledMailIDs = append(j.FiledMailIDs, m.ID)
	}
	return ok, err
}

func (j *Job) filesIncoming(m conditions.Message) bool {
	if j.Event.Name != "arrived" || j.Event.Previous != "inbox" || m.Folder == j.FilingTarget {
		return false
	}
	// 连续来信任务会引用更早的邮件，只提醒这次触发任务的新信。
	if oneOf(j.Workflow.Event, "thread_burst", "repeated_sender") && m.ID != j.Event.Object {
		return false
	}
	return j.FilingTarget == "archive" || mailfolders.IsCustom(j.FilingTarget)
}

// 每组本地操作与远端同步队列一并提交。执行过程不会再次触发本地订阅。
func (j *Job) apply(ctx context.Context, tx *sql.Tx, now time.Time) error {
	if j.Trial {
		return j.end(tx, "completed", "")
	}
	if _, err := tx.Exec("SAVEPOINT native_operations"); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO automation_quiet VALUES('actions')`); err != nil {
		return err
	}
	for _, ref := range j.Refs {
		if ref.Kind == "mail" {
			j.MailIDs = append(j.MailIDs, ref.ID)
		}
	}
	for _, action := range j.Workflow.Actions {
		if action.Type == "agent" {
			continue
		}
		if err := j.action(ctx, tx, action, now); err != nil {
			if _, err = tx.Exec("ROLLBACK TO native_operations"); err != nil {
				return err
			}
			if _, err = tx.Exec("RELEASE native_operations"); err != nil {
				return err
			}
			j.MailIDs, j.Notification, j.Calendar, j.Reminder, j.ChangedMail = nil, "", false, false, false
			j.FiledMailIDs = nil
			return j.end(tx, "failed", "action")
		}
	}
	if _, err := tx.Exec(`DELETE FROM automation_quiet WHERE reason='actions'`); err != nil {
		return err
	}
	if _, err := tx.Exec("RELEASE native_operations"); err != nil {
		return err
	}
	return j.end(tx, "completed", "")
}

func (j *Job) end(tx *sql.Tx, status, reason string) error {
	j.Status = status
	_, err := tx.Exec(`UPDATE agent_automation_runs SET status=?,reason=? WHERE id=?`, status, reason, j.ID)
	return err
}

func (j *Job) action(ctx context.Context, tx *sql.Tx, a Action, now time.Time) error {
	var err error
	ids := j.MailIDs
	if !oneOf(a.Type, "notify", "todo", "remind") {
		j.ChangedMail = true
	}
	switch a.Type {
	case "notify":
		title := strings.TrimSpace(a.Target)
		if title == "" {
			title = j.Name
		}
		if j.Notification != "" {
			j.Notification += " · "
		}
		j.Notification += title
	case "todo":
		j.Calendar = true
		if len(ids) == 0 {
			return createTodo(tx, a, j.AccountID, "", now)
		}
		for _, ref := range j.Refs {
			if ref.Kind != "mail" {
				continue
			}
			if err = createTodo(tx, a, ref.Account, ref.ID, now); err != nil {
				return err
			}
		}
	case "remind":
		j.Reminder = true
		for _, ref := range j.Refs {
			if ref.Kind != "mail" {
				continue
			}
			if err = followup.Set(ctx, tx, ref.Account, ref.ID, a.Days, now); err != nil {
				return err
			}
		}
	case "read", "unread":
		_, err = syncer.MarkReadTx(tx, ids, a.Type == "read")
	case "star", "unstar":
		_, err = syncer.SetStarTx(tx, ids, a.Type == "star")
	case "archive", "move":
		target := a.Target
		if a.Type == "archive" {
			target = "archive"
		}
		_, err = syncer.MoveMessagesTx(tx, ids, target)
	case "add_label":
		err = search.ApplyLabelsTx(tx, ids, []string{a.Target}, nil)
	case "remove_label":
		err = search.ApplyLabelsTx(tx, ids, nil, []string{a.Target})
	default:
		return invalid("无法执行此操作")
	}
	return err
}

func createTodo(tx *sql.Tx, a Action, account, mail string, now time.Time) error {
	if account == "" {
		if err := tx.QueryRow(`SELECT id FROM accounts ORDER BY rowid LIMIT 1`).Scan(&account); err != nil {
			return err
		}
	}
	start := now.AddDate(0, 0, a.Days).Truncate(time.Minute)
	_, err := tx.Exec(`INSERT INTO calendar_events(uid,account_id,message_id,title,start_at,end_at,is_all_day,timezone,location,meeting_link,description,rsvp_status,method,source,updated_at)
 VALUES (?,?,?,?,?,?,0,'','','','','accepted','PUBLISH','manual',?)`, "note-"+rand.Text()+"@omnimail.local", account, mail, strings.TrimSpace(a.Target), start.UnixMilli(), start.Add(30*time.Minute).UnixMilli(), now.UnixMilli())
	return err
}
