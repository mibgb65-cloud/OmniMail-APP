// Package followup 保存用户标记为待回复的原信。提醒独立于已读状态和所在文件夹。
package followup

import (
	"context"
	"database/sql"
	"omnimail/internal/apperr"
	"strings"
	"time"
)

type Reminder struct {
	MailID    string `json:"mailId"`
	AccountID string `json:"accountId"`
	Subject   string `json:"subject"`
	Sender    string `json:"sender"`
	DueAt     int64  `json:"dueAt"`
	Days      int    `json:"days"`
}

func List(ctx context.Context, db *sql.DB) ([]Reminder, error) {
	rows, err := db.QueryContext(ctx, `SELECT r.message_id,m.account_id,m.subject,coalesce(nullif(m.sender_name,''),m.sender_email),r.due_at,r.days
 FROM reply_reminders r JOIN messages m ON m.id=r.message_id ORDER BY r.due_at,r.message_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Reminder{}
	for rows.Next() {
		var item Reminder
		if err := rows.Scan(&item.MailID, &item.AccountID, &item.Subject, &item.Sender, &item.DueAt, &item.Days); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type reminderWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func Set(ctx context.Context, db reminderWriter, account, mailID string, days int, now time.Time) error {
	if account == "" || mailID == "" || days < 0 || days > 365 {
		return apperr.New(apperr.CodeInvalidInput, "请选择原信，并设置 1 至 365 天后的提醒")
	}
	if days == 0 {
		_, err := db.ExecContext(ctx, `DELETE FROM reply_reminders WHERE message_id=? AND EXISTS(SELECT 1 FROM messages WHERE id=? AND account_id=?)`, mailID, mailID, account)
		return err
	}
	// 以本机的日历日计算，夏令时切换时仍在相同本地时刻提醒。
	due := now.AddDate(0, 0, days).UnixMilli()
	// 成功回复的记录跟随原信。升级前的旧邮件另查同一会话的已发副本。
	res, err := db.ExecContext(ctx, `INSERT INTO reply_reminders(message_id,due_at,days)
 SELECT m.id,?,? FROM messages m WHERE m.id=? AND m.account_id=? AND m.folder NOT IN ('sent','drafts','outbox','scheduled','trash','spam')
 AND NOT EXISTS (SELECT 1 FROM outbox_jobs WHERE message_id=m.id)
 AND NOT EXISTS (SELECT 1 FROM answered_messages WHERE message_id=m.id)
 AND NOT EXISTS (SELECT 1 FROM messages s WHERE s.thread_id=m.thread_id AND s.account_id=m.account_id AND s.folder='sent'
   AND trim(s.subject) NOT LIKE 'fw:%' AND trim(s.subject) NOT LIKE 'fwd:%'
   AND trim(s.subject) NOT LIKE '转发:%' AND trim(s.subject) NOT LIKE '转发：%'
   AND s.in_reply_to=m.rfc_message_id AND m.rfc_message_id<>'' AND s.received_at>=m.received_at)
 ON CONFLICT(message_id) DO UPDATE SET due_at=excluded.due_at,days=excluded.days,notified_at=0,shown_at=0`, due, days, mailID, account)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n != 1 {
		return apperr.New(apperr.CodeInvalidInput, "原信已回复或不可用")
	}
	return err
}

// 从其他客户端同步回来的已发邮件，只有明确指向该原信才解除提醒。
func ClearSyncedReply(tx *sql.Tx, account, replyTo, subject string) error {
	id := strings.Trim(strings.TrimSpace(replyTo), "<>")
	subject = strings.ToLower(strings.TrimSpace(subject))
	if id == "" || strings.HasPrefix(subject, "fw:") || strings.HasPrefix(subject, "fwd:") || strings.HasPrefix(subject, "转发:") || strings.HasPrefix(subject, "转发：") {
		return nil
	}
	_, err := tx.Exec(`INSERT OR IGNORE INTO answered_messages(message_id)
  SELECT id FROM messages WHERE account_id=? AND rfc_message_id=?`, account, id)
	return err
}

type Due struct {
	ProfileID string `json:"profileId"`
	AccountID string `json:"accountId"`
	MailID    string `json:"mailId"`
	Count     int    `json:"count"`
}

// 后台可能早于工作台启动。系统通知和应用内提示各自领取一次。
func Claim(ctx context.Context, db *sql.DB, now time.Time) (Due, error) {
	return claimDue(ctx, db, now, "notified_at")
}

func ClaimInApp(ctx context.Context, db *sql.DB, now time.Time) (Due, error) {
	return claimDue(ctx, db, now, "shown_at")
}

func claimDue(ctx context.Context, db *sql.DB, now time.Time, stampColumn string) (Due, error) {
	var item Due
	var exists bool
	stamp := now.UnixMilli()
	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM reply_reminders WHERE `+stampColumn+`=0 AND due_at<=?)`, stamp).Scan(&exists)
	if err != nil || !exists {
		return item, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return item, err
	}
	defer tx.Rollback()
	err = tx.QueryRow(`SELECT m.account_id,r.message_id FROM reply_reminders r JOIN messages m ON m.id=r.message_id
 WHERE r.`+stampColumn+`=0 AND r.due_at<=? ORDER BY r.due_at,r.message_id LIMIT 1`, stamp).Scan(&item.AccountID, &item.MailID)
	if err == sql.ErrNoRows {
		return Due{}, nil
	}
	if err != nil {
		return item, err
	}
	res, err := tx.Exec(`UPDATE reply_reminders SET `+stampColumn+`=? WHERE `+stampColumn+`=0 AND due_at<=?`, stamp, stamp)
	if err != nil {
		return item, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return item, err
	}
	item.Count = int(n)
	return item, tx.Commit()
}
