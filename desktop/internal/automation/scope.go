package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"omnimail/internal/search"
)

// 当前列表沿用邮件搜索解析器，包括高级语法和所有未加载的分页。
func (w *Workflow) viewClause() (string, []any, error) {
	if w.View == nil {
		return "", nil, nil
	}
	where, args, err := search.UnreadViewPredicate(*w.View)
	if err != nil || where == "" {
		return "", nil, err
	}
	return " AND id IN (SELECT m.id FROM messages m WHERE " + where + ")", args, nil
}

func (w *Workflow) inView(tx *sql.Tx, id string) (bool, error) {
	clause, args, err := w.viewClause()
	if clause == "" || err != nil {
		return err == nil, err
	}
	var found bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages WHERE id=?`+clause+")", append([]any{id}, args...)...).Scan(&found)
	return found, err
}

func RunView(ctx context.Context, db *sql.DB, id string, revision int, view search.MailSearchQuery, threadMail string, now time.Time) (int, error) {
	where, args, err := search.UnreadViewPredicate(view)
	if err != nil {
		return 0, err
	}
	if threadMail != "" {
		if !valid(threadMail, 256) {
			return 0, invalid("会话无效")
		}
		where = "(m.account_id,m.thread_id) IN (SELECT account_id,thread_id FROM messages WHERE id=? AND thread_id<>'')"
		args = []any{threadMail}
	}
	if where != "" {
		where = " AND (" + where + ")"
	}
	rows, err := db.QueryContext(ctx, `SELECT m.id FROM messages m WHERE m.folder NOT IN ('trash','spam','drafts','outbox','scheduled')`+where+" LIMIT 10001", args...)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var item string
		if err = rows.Scan(&item); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return 0, err
	}
	return RunSelection(ctx, db, id, revision, ids, "", now)
}

// 运行前和领取时都验证客户端、授权及邮箱范围，防止撤销权限后待执行请求仍生效。
func externalAccess(tx *sql.Tx, client string, ids []string) error {
	data, _ := json.Marshal(ids)
	var allowed bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM mcp_clients c WHERE c.id=?1 AND c.transport='mcp' AND c.revoked_at IS NULL
 AND 'run_automation' IN (SELECT value FROM json_each(c.scopes_json)) AND NOT EXISTS (SELECT 1 FROM json_each(?2) item
 LEFT JOIN messages m ON m.id=item.value LEFT JOIN accounts a ON a.id=m.account_id
 WHERE a.id IS NULL OR lower(a.provider) IN ('muse','musemail') OR lower(substr(a.email,instr(a.email,'@')+1))='muse.ai'
 OR (c.all_accounts=0 AND m.account_id NOT IN(SELECT value FROM json_each(c.allowed_account_ids_json)))))`, client, string(data)).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return invalid("此客户端或所选邮件未获得运行授权")
	}
	return nil
}
