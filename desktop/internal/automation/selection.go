package automation

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"time"

	"omnimail/internal/conditions"
)

type PreviewResult struct {
	HitCount int      `json:"hitCount"`
	Samples  []Sample `json:"samples"`
}
type Sample struct {
	ID          string `json:"id"`
	Subject     string `json:"subject"`
	SenderEmail string `json:"senderEmail"`
}

func Preview(ctx context.Context, db *sql.DB, w Workflow, now time.Time) (PreviewResult, error) {
	result := PreviewResult{Samples: []Sample{}}
	if err := w.validateFilter(); err != nil {
		return result, err
	}
	if !w.messageEvent() || oneOf(w.Event, "scheduled", "send_failed") {
		return result, invalid("此事件没有可预览的历史邮件")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	_, err = selectMessages(tx, "", &w, nil, now.UnixMilli(), &result)
	return result, err
}

func selectMessages(tx *sql.Tx, taskID string, w *Workflow, ids []string, now int64, preview *PreviewResult) ([]candidate, error) {
	query := `folder NOT IN ('trash','spam','drafts','outbox','scheduled')`
	clause, args, err := w.viewClause()
	if err != nil {
		return nil, err
	}
	query += clause
	if len(w.Accounts) > 0 {
		raw, _ := json.Marshal(w.Accounts)
		query += " AND account_id IN (SELECT value FROM json_each(?))"
		args = append(args, string(raw))
	}
	if ids != nil {
		raw, _ := json.Marshal(ids)
		query += " AND id IN (SELECT value FROM json_each(?))"
		args = append(args, string(raw))
	}
	if w.Event == "rule_hit" {
		query += " AND id IN (SELECT message_id FROM automation_rule_hits WHERE rule_id=?)"
		args = append(args, w.Target)
	}
	if w.Event == "folder_enter" {
		query += " AND folder=?"
		args = append(args, w.Target)
	}
	if w.Event == "label_add" {
		query += " AND id IN (SELECT message_id FROM message_labels WHERE label_id=?)"
		args = append(args, w.Target)
	}
	nodes := w.selectNodes()
	rows, err := conditions.Select(tx, nodes, query+" ORDER BY received_at DESC,id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var matches []candidate
	for rows.Next() {
		m, err := conditions.Read(tx, rows, nodes)
		if err != nil {
			return nil, err
		}
		if err = messageFacts(tx, &m, w, now); err != nil {
			return nil, err
		}
		if !w.match(m.Values) {
			continue
		}
		if preview != nil {
			ok, checkErr := previewMatch(tx, w, m)
			if checkErr != nil {
				return nil, checkErr
			}
			if !ok {
				continue
			}
			preview.HitCount++
			if len(preview.Samples) < 5 {
				preview.Samples = append(preview.Samples, Sample{m.ID, m.Parsed.Subject, m.Parsed.Sender.Email})
			}
			continue
		}
		matches = append(matches, candidateFor(m, w.OncePerMail))
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if taskID != "" && w.OncePerMail {
		return unprocessed(tx, taskID, matches)
	}
	return matches, nil
}

func RunSelection(ctx context.Context, db *sql.DB, id string, revision int, ids []string, client string, now time.Time) (int, error) {
	if len(ids) == 0 || len(ids) > 10000 || !valid(id, 128) {
		return 0, invalid("请选择 1 至 10000 封邮件")
	}
	for _, item := range ids {
		if item == "" || !valid(item, 256) {
			return 0, invalid("邮件标识无效")
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	t, err := loadTask(tx, id)
	if err != nil {
		return 0, err
	}
	event := "manual"
	if client != "" {
		if err = externalAccess(tx, client, ids); err != nil {
			return 0, err
		}
		event = "external"
	}
	if t.Workflow == nil || t.Workflow.Event != event || client != "" && t.Workflow.Target != client || !t.Enabled || t.ProposedBy != "" || t.Revision != revision {
		return 0, invalid("任务已更改或未启用")
	}
	refs, err := selectMessages(tx, t.ID, t.Workflow, ids, now.UnixMilli(), nil)
	if err != nil {
		return 0, err
	}
	if len(refs) == 0 {
		return 0, invalid("所选邮件均未满足执行条件")
	}
	if err = enqueueSelection(tx, t, refs, event+":"+rand.Text(), now.UnixMilli()); err != nil {
		return 0, err
	}
	return len(refs), tx.Commit()
}
