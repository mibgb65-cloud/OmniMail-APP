package search

import (
	"context"
	"database/sql"
	"strings"
)

var escapeLike = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

func literalTerm(term string, body bool) (string, []any) {
	like := "%" + escapeLike.Replace(term) + "%"
	predicate := `(m.subject LIKE ? ESCAPE '\' OR m.sender_name LIKE ? ESCAPE '\' OR m.sender_email LIKE ? ESCAPE '\'`
	args := []any{like, like, like}
	if body {
		predicate += ` OR (CASE WHEN trim(coalesce(m.body_text,''), char(9,10,11,12,13,32,160,12288))='' THEN m.snippet ELSE m.body_text END) LIKE ? ESCAPE '\'`
		args = append(args, like)
	}
	return predicate + ")", args
}

// LocalLookup 按指定邮箱的时间范围或原信查找候选。只返回定位信息，正文须单独授权读取。
type LocalLookup struct {
	AllAccounts bool
	AccountID   string
	ThreadOf    string
	Query       string
	AnyTerms    [][]string
	From, Until int64
}

type LocalMatch struct {
	ID         string
	ReceivedAt int64
	Folder     string
}

// Recent 先按邮箱和时间缩小范围，再逐词匹配。兼容尚未写入全文索引的邮件，
// 附件名和搜索框操作符均不参与。取完一页即释放连接，供调用方逐封复核。
func (q LocalLookup) Recent(ctx context.Context, db *sql.DB, before *LocalMatch, limit int) ([]LocalMatch, error) {
	query := `SELECT m.id,m.received_at,m.folder FROM messages m WHERE m.ai_blocked=0
 AND m.folder NOT IN ('spam','trash','drafts','outbox')`
	var args []any
	if q.AllAccounts && q.AccountID == "" && q.ThreadOf == "" {
		query += ` AND EXISTS(SELECT 1 FROM accounts a WHERE a.id=m.account_id)`
	} else {
		query += ` AND m.account_id=?`
		args = append(args, q.AccountID)
	}
	if q.ThreadOf != "" {
		query += ` AND m.thread_id=(SELECT NULLIF(thread_id,'') FROM messages WHERE id=? AND account_id=?) AND m.id<>?`
		args = append(args, q.ThreadOf, q.AccountID, q.ThreadOf)
	} else {
		terms := strings.Fields(q.Query)
		if len(terms) == 0 && len(q.AnyTerms) == 0 {
			return nil, nil
		}
		query += ` AND m.received_at>=? AND m.received_at<?`
		args = append(args, q.From, q.Until)
		for _, term := range terms {
			predicate, values := literalTerm(term, true)
			query += " AND " + predicate
			args = append(args, values...)
		}
		for _, group := range q.AnyTerms {
			var alternatives []string
			for _, term := range group {
				predicate, values := literalTerm(term, true)
				alternatives = append(alternatives, predicate)
				args = append(args, values...)
			}
			query += " AND (" + strings.Join(alternatives, " OR ") + ")"
		}
	}
	if before != nil {
		query += ` AND (m.received_at,m.id)<(?,?)`
		args = append(args, before.ReceivedAt, before.ID)
	}
	rows, err := db.QueryContext(ctx, query+` ORDER BY m.received_at DESC,m.id DESC LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var matches []LocalMatch
	for rows.Next() {
		var m LocalMatch
		if err := rows.Scan(&m.ID, &m.ReceivedAt, &m.Folder); err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}
