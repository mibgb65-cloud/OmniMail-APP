package automation

import (
	"database/sql"
	"omnimail/internal/conditions"
)

func transition(tx *sql.Tx, t Task, e Event, m conditions.Message) error {
	w := t.Workflow
	match := w.match(m.Values)
	if match && !w.match(eventValues(m.Values, e)) {
		match = false
	}
	if !match {
		_, err := tx.Exec(`DELETE FROM automation_matches WHERE task_id=? AND object_id=?`, t.ID, m.ID)
		return err
	}
	// 启用前已存在的邮件，首次收到变更时用旧值复核，避免无关字段更新触发。
	if e.Name != "arrived" {
		old := priorValues(m.Values, e)
		if w.match(old) {
			return nil
		}
	}
	result, err := tx.Exec(`INSERT INTO automation_matches(task_id,object_id,stamp) VALUES (?,?,'1') ON CONFLICT DO NOTHING`, t.ID, m.ID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		return err
	}
	key := "match:" + number(e.ID)
	if e.Name == "age" {
		key = "age:" + m.ID + ":" + e.Previous
	}
	if w.OncePerMail {
		key = mailIdentity(m)
	}
	return enqueue(tx, t, e, []Reference{{"mail", m.ID, m.Account}}, key, e.At)
}

func priorValues(current conditions.Values, e Event) conditions.Values {
	v := conditions.Values{}
	for key, val := range current {
		v[key] = val
	}
	switch e.Name {
	case "age":
		v.Set("age_hours", e.Previous)
	case "folder":
		v.Set("folder", e.Previous)
		v.Flag("snoozed", e.Previous == "snoozed")
	case "read_state":
		v.Flag("unread", e.Previous == "1")
	case "star_state":
		v.Flag("starred", e.Previous == "1")
	case "label_add", "rule_hit":
		key := "label"
		if e.Name == "rule_hit" {
			key = "rule"
		}
		v[key] = nil
		for _, value := range current[key] {
			if value != e.Value {
				v[key] = append(v[key], value)
			}
		}
	case "label_remove":
		v["label"] = append(current["label"], e.Value)
	case "answer_change":
		v.Flag("answered", false)
	case "reminder_change":
		v.Flag("waiting", false)
	case "reminder_removed":
		v.Flag("waiting", true)
	}
	return v
}

// 快速连续改动可能在派发时已经恢复原值。用事件发生时的新值判断中间是否已退出匹配。
func eventValues(current conditions.Values, e Event) conditions.Values {
	switch e.Name {
	case "folder", "read_state", "star_state":
		e.Previous = e.Value
	case "label_add":
		e.Name = "label_remove"
	case "label_remove":
		e.Name = "label_add"
	case "reminder_change":
		e.Name = "reminder_removed"
	case "reminder_removed":
		e.Name = "reminder_change"
	default:
		return current
	}
	return priorValues(current, e)
}

// 按同一个窗口合并一组来信，传给智能体的每封邮件都必须独立满足条件。
func cluster(tx *sql.Tx, t Task, e Event, m conditions.Message) error {
	w := t.Workflow
	column, object := "thread_id", m.Thread
	if w.Event == "repeated_sender" {
		column, object = "sender_email", m.Parsed.Sender.Email
	}
	start := addMinutes(m.Received, -w.Minutes)
	clause, args, err := w.viewClause()
	if err != nil {
		return err
	}
	filters := `account_id=? AND ` + column + `=? COLLATE NOCASE AND received_at BETWEEN ? AND ? AND folder NOT IN ('sent','drafts','scheduled','outbox','spam','trash')`
	params := []any{m.Account, object, start, m.Received}
	if w.Event == "repeated_sender" {
		filters += ` AND received_at>coalesce((SELECT max(r.received_at) FROM messages r JOIN answered_messages a ON a.message_id=r.id WHERE r.account_id=? AND r.sender_email=? COLLATE NOCASE AND r.received_at<=?),0)`
		params = append(params, m.Account, object, m.Received)
	}
	nodes := w.selectNodes()
	rows, err := conditions.Select(tx, nodes, filters+clause+" ORDER BY received_at DESC,id DESC", append(params, args...)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	var matches []candidate
	for rows.Next() {
		other, err := conditions.Read(tx, rows, nodes)
		if err != nil {
			return err
		}
		if err = messageFacts(tx, &other, w, e.At); err != nil {
			return err
		}
		if other.Values.First("direction") != "in" || !w.match(other.Values) {
			continue
		}
		matches = append(matches, candidateFor(other, w.OncePerMail))
		if !w.OncePerMail && len(matches) == 64 {
			break
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if w.OncePerMail {
		matches, err = unprocessed(tx, t.ID, matches)
	}
	if err != nil || len(matches) < w.Count {
		return err
	}
	result, err := tx.Exec(`INSERT INTO automation_matches(task_id,object_id,stamp) VALUES(?,?,?)
 ON CONFLICT(task_id,object_id) DO UPDATE SET stamp=excluded.stamp WHERE CAST(stamp AS INTEGER)<?`, t.ID, fingerprint(m.Account, object), number(m.Received), start)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	return enqueueBatch(tx, t, e, matches[:min(64, len(matches))], "cluster:"+mailIdentity(m))
}
