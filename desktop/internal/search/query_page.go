package search

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

// 首屏可在取页时统计总数。只需要下一页游标的工具无需再扫描整座邮箱。
func messagePage(ctx context.Context, db *sql.DB, q MailSearchQuery, whereSQL string, args []any, blockRemoteImages, countWithPage bool) (MessageListPage, error) {
	var total int
	selectCols := "m.id, m.received_at"
	join := ""
	countExpr := "COUNT(*) OVER()"
	grouped := q.GroupBySender && q.ExactSender == nil
	if grouped {
		join = senderGroupJoin(whereSQL)
		args = append(args, args...)
		whereSQL = andWhere(whereSQL, "coalesce(g.position,1)=1")
		selectCols += ", coalesce(g.size,1), coalesce(g.unread,0)"
		countExpr = "SUM(coalesce(g.size,1)) OVER()"
	}
	if countWithPage {
		selectCols += ", " + countExpr
	}
	order, comparison := " DESC", " < "
	if q.Ascending {
		order, comparison = " ASC", " > "
	}
	if parts := strings.SplitN(strings.TrimPrefix(strings.TrimSpace(q.Cursor), "asc:"), ":", 2); len(parts) == 2 {
		if curTs, err := strconv.ParseInt(parts[0], 10, 64); err == nil {
			curClause := "(m.received_at, m.id)" + comparison + "(?, ?)"
			whereSQL = andWhere(whereSQL, curClause)
			args = append(args, curTs, parts[1])
		}
	}

	limit := q.Limit
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}
	rows, err := db.QueryContext(ctx, `SELECT `+selectCols+` FROM messages m`+join+whereSQL+` ORDER BY m.received_at`+order+`, m.id`+order+` LIMIT ?`, append(args, limit+1)...)
	if err != nil {
		return MessageListPage{}, err
	}
	defer rows.Close()
	var ids []string
	groups := make(map[string]*SenderGroupSummary)
	var lastTs int64
	var lastID string
	for rows.Next() {
		var id string
		var ts int64
		dest := []any{&id, &ts}
		var summary SenderGroupSummary
		if grouped {
			dest = append(dest, &summary.Count, &summary.Unread)
		}
		if countWithPage {
			dest = append(dest, &total)
		}
		if err := rows.Scan(dest...); err != nil {
			return MessageListPage{}, err
		}
		ids = append(ids, id)
		if summary.Count > 1 {
			groups[id] = &summary
		}
		if len(ids) <= limit {
			lastTs, lastID = ts, id
		}
	}
	if err := rows.Err(); err != nil {
		return MessageListPage{}, err
	}
	_ = rows.Close()

	nextCursor := ""
	if len(ids) > limit {
		ids = ids[:limit]
		nextCursor = MessageCursor(lastTs, lastID, q.Ascending)
	}
	items, err := loadMessageListItems(db, ids, blockRemoteImages)
	if err != nil {
		return MessageListPage{}, err
	}
	for i := range items {
		items[i].SenderGroup = groups[items[i].ID]
	}
	return MessageListPage{Items: items, NextCursor: nextCursor, TotalCount: total}, nil
}

func MessageCursor(stamp int64, id string, ascending bool) string {
	cursor := fmt.Sprintf("%d:%s", stamp, id)
	if ascending {
		return "asc:" + cursor
	}
	return cursor
}

func andWhere(where, predicate string) string {
	if where == "" {
		return " WHERE " + predicate
	}
	return where + " AND " + predicate
}
