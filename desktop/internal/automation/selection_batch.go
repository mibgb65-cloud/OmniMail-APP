package automation

import (
	"database/sql"
	"encoding/json"
	"slices"

	"omnimail/internal/conditions"
)

type candidate struct {
	ref      Reference
	identity string
}

func candidateFor(m conditions.Message, once bool) candidate {
	c := candidate{ref: Reference{"mail", m.ID, m.Account}}
	if once {
		c.identity = mailIdentity(m)
	}
	return c
}

// 同一批次、等待中的任务和已领取的任务统一去重。取消和过期的排队项可以再次选择。
func unprocessed(tx *sql.Tx, taskID string, matches []candidate) ([]candidate, error) {
	if len(matches) == 0 {
		return nil, nil
	}
	used := map[string]bool{}
	rows, err := tx.Query(`SELECT item.value FROM agent_automation_runs r JOIN automation_context c ON c.run_id=r.id
 JOIN json_each(c.detail,'$.Identities') item WHERE r.task_id=? AND r.status IN ('queued','delayed')`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if err = collectKeys(rows, used); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(matches))
	for _, m := range matches {
		keys = append(keys, m.identity)
	}
	raw, _ := json.Marshal(keys)
	rows, err = tx.Query(`SELECT identity FROM automation_once WHERE task_id=? AND identity IN (SELECT value FROM json_each(?))`, taskID, string(raw))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if err = collectKeys(rows, used); err != nil {
		return nil, err
	}
	result := matches[:0]
	for _, m := range matches {
		if used[m.identity] {
			continue
		}
		used[m.identity] = true
		result = append(result, m)
	}
	return result, nil
}

func collectKeys(rows *sql.Rows, set map[string]bool) error {
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return err
		}
		set[key] = true
	}
	return rows.Err()
}

func markUsed(tx *sql.Tx, taskID string, identities []string) error {
	raw, _ := json.Marshal(identities)
	_, err := tx.Exec(`INSERT INTO automation_once(task_id,identity) SELECT ?,value FROM json_each(?)`, taskID, string(raw))
	return err
}

func enqueueSelection(tx *sql.Tx, t Task, matches []candidate, key string, now int64) error {
	size := 64
	if t.Workflow.Semantic != "" {
		size = 1
	}
	// 邮箱间不共享会话，保持各邮箱内原有的时间顺序。
	var accounts []string
	byAccount := map[string][]candidate{}
	for _, m := range matches {
		account := m.ref.Account
		if len(byAccount[account]) == 0 {
			accounts = append(accounts, account)
		}
		byAccount[account] = append(byAccount[account], m)
	}
	for _, account := range accounts {
		for batch := range slices.Chunk(byAccount[account], size) {
			e := Event{Name: t.Workflow.Event, At: now, Account: account}
			if err := enqueueBatch(tx, t, e, batch, key+":"+batch[0].ref.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func enqueueBatch(tx *sql.Tx, t Task, e Event, batch []candidate, key string) error {
	refs := make([]Reference, 0, len(batch))
	for _, m := range batch {
		refs = append(refs, m.ref)
		if m.identity != "" {
			e.Identities = append(e.Identities, m.identity)
		}
	}
	return enqueue(tx, t, e, refs, key, e.At)
}

// 数量按任务的原始选区计算。首次领取时复核所有分批，避免先执行的操作让后续分批失效。
func (j *Job) thresholdReached(tx *sql.Tx, taskID string, now int64) (bool, error) {
	rows, err := tx.Query(`SELECT r.status,c.refs FROM agent_automation_runs r JOIN automation_context c ON c.run_id=r.id
 WHERE r.task_id=? AND r.queued_at=? AND r.id<>? AND c.event='threshold'`, taskID, j.Event.At, j.ID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var status, raw string
		if err = rows.Scan(&status, &raw); err != nil {
			return false, err
		}
		if oneOf(status, "completed", "applying", "waiting_input", "waiting_permission") {
			return true, nil
		}
		if !oneOf(status, "queued", "delayed") {
			continue
		}
		var refs []Reference
		if err = json.Unmarshal([]byte(raw), &refs); err != nil {
			return false, err
		}
		for _, ref := range refs {
			ids = append(ids, ref.ID)
		}
	}
	if err = rows.Err(); err != nil || len(ids)+len(j.Refs) < j.Workflow.Count {
		return false, err
	}
	matches, err := selectMessages(tx, "", j.Workflow, ids, now, nil)
	return len(matches)+len(j.Refs) >= j.Workflow.Count, err
}
