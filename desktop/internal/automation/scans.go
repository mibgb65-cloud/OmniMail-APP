package automation

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// 用持久化游标补查到期提醒、日程场次和阈值，不依赖桌面通知是否开启。
func ScanDue(ctx context.Context, db *sql.DB, at time.Time) error {
	now := at.UnixMilli()
	rows, err := db.QueryContext(ctx, `SELECT s.task_id FROM automation_specs s JOIN agent_automations a ON a.id=s.task_id WHERE a.enabled=1
 AND s.scan_at<=? AND (s.event<>'threshold' OR s.dirty=1 OR instr(s.spec,'"age_hours"')>0) AND s.event IN ('meeting_before','meeting_end','todo_due','todo_overdue','reminder_due','contact_idle','threshold','draft_idle','matched')`, now-30000)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		if err := scanDueTask(ctx, db, id, now); err != nil {
			failures = append(failures, err)
		}
		if ctx.Err() != nil {
			break
		}
	}
	return errors.Join(failures...)
}

func scanDueTask(ctx context.Context, db *sql.DB, id string, now int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var since int64
	err = tx.QueryRow(`SELECT max(start_at-1,scan_at) FROM automation_specs WHERE task_id=? AND scan_at<=?`, id, now-30000).Scan(&since)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	t, err := loadTask(tx, id)
	if err != nil || !t.Enabled || t.Workflow == nil {
		return err
	}
	switch t.Workflow.Event {
	case "meeting_before", "meeting_end", "todo_due", "todo_overdue":
		err = scanCalendar(tx, t, since, now)
	case "threshold":
		err = scheduledMail(tx, t, "threshold:"+number(now), now)
	case "matched":
		err = scanAgeEdges(tx, t, since, now)
	default:
		err = scanDeadlines(tx, t, since, now)
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE automation_specs SET scan_at=?,dirty=0 WHERE task_id=?`, now, id); err != nil {
		return err
	}
	return tx.Commit()
}

func scanDeadlines(tx *sql.Tx, t Task, since, now int64) error {
	w := t.Workflow
	query := `SELECT r.message_id,m.account_id,r.due_at FROM reply_reminders r JOIN messages m ON m.id=r.message_id WHERE r.due_at>? AND r.due_at<=?`
	low, high := since, now
	if w.Event != "reminder_due" {
		low, high = addMinutes(since, -w.Minutes), addMinutes(now, -w.Minutes)
		if w.Event == "contact_idle" {
			query = `SELECT id,source_account_id,last_contact_at FROM contacts WHERE is_blocked=0 AND last_contact_at>? AND last_contact_at<=?`
		} else {
			query = `SELECT d.id,d.account_id,d.updated_at FROM drafts d WHERE d.updated_at>? AND d.updated_at<=? AND NOT EXISTS (SELECT 1 FROM outbox_jobs j WHERE j.draft_id=d.id AND j.state<>'canceled')`
		}
	}
	rows, err := tx.Query(query, low, high)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		e := Event{At: now, Name: w.Event}
		var stamp int64
		if err = rows.Scan(&e.Object, &e.Account, &stamp); err != nil {
			return err
		}
		e.Value = number(stamp)
		if !w.allowsAccount(e.Account) {
			continue
		}
		switch w.Event {
		case "reminder_due":
			err = mailEvent(tx, t, e)
		case "draft_idle":
			err = draftEvent(tx, t, e)
		default:
			err = handle(tx, t, e)
		}
		if err != nil {
			return err
		}
	}
	return rows.Err()
}

func Unlocked(ctx context.Context, db *sql.DB, at time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = Record(tx, "unlocked", "", "", "", "", at.UnixMilli(), "unlocked")
	if err != nil {
		return err
	}
	return tx.Commit()
}
