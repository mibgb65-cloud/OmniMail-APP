package automation

import (
	"database/sql"
	"omnimail/internal/conditions"
	"strconv"
)

func scheduledMail(tx *sql.Tx, t Task, key string, now int64) error {
	w := t.Workflow
	if !w.messageEvent() {
		return enqueue(tx, t, Event{Name: "schedule", At: now}, nil, key, now)
	}
	refs, err := selectMessages(tx, t.ID, w, nil, now, nil)
	if err != nil {
		return err
	}
	if w.Event == "threshold" && w.OncePerMail {
		if len(refs) < w.Count {
			return nil
		}
	} else if w.Event == "threshold" {
		above := len(refs) >= w.Count
		result, err := tx.Exec(`UPDATE automation_specs SET above=? WHERE task_id=? AND above<>?`, above, t.ID, above)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil || !above || changed == 0 {
			return err
		}
	}
	return enqueueSelection(tx, t, refs, key, now)
}

// 年龄条件的变化没有数据库写入。只检查刚跨过边界的接收时间窗口。
func scanAgeEdges(tx *sql.Tx, t Task, since, now int64) error {
	edges := map[int64]bool{}
	var collect func([]conditions.Condition)
	collect = func(nodes []conditions.Condition) {
		for _, node := range nodes {
			if node.Field == "age_hours" {
				n, _ := strconv.ParseInt(node.Value, 10, 64)
				if n >= 0 && n < 3000000 {
					edges[n] = true
					edges[n+1] = true
				}
			}
			collect(node.Children)
		}
	}
	collect(t.Workflow.nodes())
	for hours := range edges {
		offset := hours * 3600000
		rows, err := tx.Query(`SELECT id FROM messages WHERE received_at>? AND received_at<=? AND folder NOT IN ('spam','trash','drafts','outbox','scheduled')`, since-offset, now-offset)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id string
			if err = rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			e := Event{Name: "age", Object: id, At: now, Previous: number(max(0, hours-1))}
			if err = mailEvent(tx, t, e); err != nil {
				rows.Close()
				return err
			}
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
	}
	return nil
}
