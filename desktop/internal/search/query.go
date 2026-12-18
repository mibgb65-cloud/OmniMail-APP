package search

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

func buildMessageWhere(q MailSearchQuery) (string, []any) {
	parsed := ParseKeywordOperators(q.Keyword)
	ftsExpr, shortTerms := SplitTermsForFTS(parsed.FreeTerms)
	if q.MetadataOnly {
		ftsExpr, shortTerms = "", parsed.FreeTerms
	}

	var wheres []string
	var args []any

	if len(q.AccountIDs) > 0 {
		ph := make([]string, len(q.AccountIDs))
		for i, id := range q.AccountIDs {
			ph[i] = "?"
			args = append(args, id)
		}
		wheres = append(wheres, "m.account_id IN ("+strings.Join(ph, ",")+")")
	}

	effFolder := strings.TrimSpace(q.Folder)
	if parsed.Folder != "" {
		effFolder = parsed.Folder
	}
	hasSearch := strings.TrimSpace(q.Keyword) != "" || q.From != "" || q.To != "" || q.DateFrom > 0 || q.DateTo > 0 || len(q.LabelIDs) > 0
	// 目录内的星标筛选仍受当前目录约束，全局星标入口单独排除垃圾邮件和回收站。
	if q.Tab == "starred" && effFolder != "" && effFolder != "all" && effFolder != "starred" {
		wheres = append(wheres, "m.is_starred=1", "m.folder = ?")
		args = append(args, effFolder)
	} else if effFolder == "starred" || parsed.OnlyStarred || q.Tab == "starred" {
		wheres = append(wheres, "m.is_starred=1")
		if !q.IncludeAllFolders {
			wheres = append(wheres, "m.folder NOT IN ('trash','spam')")
		}
	} else if effFolder != "" && effFolder != "all" && (!hasSearch || q.IncludeAllFolders) {
		wheres = append(wheres, "m.folder = ?")
		args = append(args, effFolder)
	} else if effFolder != "" && effFolder != "all" && q.Folder != "inbox" {
		wheres = append(wheres, "m.folder = ?")
		args = append(args, effFolder)
	} else if !hasSearch && !q.IncludeAllFolders {
		wheres = append(wheres, "m.folder = 'inbox'")
	}

	if q.Tab == "unread" || parsed.OnlyUnread {
		wheres = append(wheres, "m.is_unread = 1")
	}
	if q.Tab == "attachments" || (q.HasAttachment != nil && *q.HasAttachment) || (parsed.HasAttachment != nil && *parsed.HasAttachment) {
		wheres = append(wheres, "m.has_attachments = 1")
	}
	fromVal := firstNonEmptyStr(q.From, parsed.From)
	if fromVal != "" {
		like := "%" + fromVal + "%"
		wheres = append(wheres, "(m.sender_email LIKE ? OR m.sender_name LIKE ?)")
		args = append(args, like, like)
	}
	toVal := firstNonEmptyStr(q.To, parsed.To)
	if toVal != "" {
		like := "%" + toVal + "%"
		wheres = append(wheres, "(m.to_json LIKE ? OR m.cc_json LIKE ? OR m.bcc_json LIKE ?)")
		args = append(args, like, like, like)
	}
	if q.DateFrom > 0 {
		wheres = append(wheres, "m.received_at >= ?")
		args = append(args, q.DateFrom)
	}
	if q.DateTo > 0 {
		wheres = append(wheres, "m.received_at <= ?")
		args = append(args, q.DateTo)
	}
	if len(q.LabelIDs) > 0 {
		ph := make([]string, len(q.LabelIDs))
		for i, lid := range q.LabelIDs {
			ph[i] = "?"
			args = append(args, lid)
		}
		wheres = append(wheres, "EXISTS (SELECT 1 FROM message_labels ml WHERE ml.message_id = m.id AND ml.label_id IN ("+strings.Join(ph, ",")+"))")
	}
	if ftsExpr != "" {
		wheres = append(wheres, "m.id IN (SELECT message_id FROM messages_fts WHERE messages_fts MATCH ?)")
		args = append(args, ftsExpr)
	}
	for _, st := range shortTerms {
		like := "%" + st + "%"
		if q.MetadataOnly {
			like = "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(st) + "%"
			wheres = append(wheres, `(m.subject LIKE ? ESCAPE '\' OR m.sender_name LIKE ? ESCAPE '\' OR m.sender_email LIKE ? ESCAPE '\')`)
			args = append(args, like, like, like)
		} else {
			wheres = append(wheres, "(m.subject LIKE ? OR m.sender_name LIKE ? OR m.sender_email LIKE ? OR m.body_text LIKE ?)")
			args = append(args, like, like, like, like)
		}
	}

	whereSQL := ""
	if len(wheres) > 0 {
		whereSQL = " WHERE " + strings.Join(wheres, " AND ")
	}
	return whereSQL, args
}

func ListMessages(db *sql.DB, q MailSearchQuery, blockRemoteImages bool) (MessageListPage, error) {
	whereSQL, args := buildMessageWhere(q)
	var total int
	// 短词无法使用 trigram。第一页用同一次正文扫描取得匹配总数和页面，避免重读大邮件。
	countWithPage := q.Cursor == "" && strings.Contains(whereSQL, "m.body_text LIKE")
	selectCols := "m.id, m.received_at"
	if countWithPage {
		selectCols += ", COUNT(*) OVER()"
	} else {
		if err := db.QueryRow(messageCountSQL(q, whereSQL), args...).Scan(&total); err != nil {
			return MessageListPage{}, err
		}
	}

	if parts := strings.SplitN(strings.TrimSpace(q.Cursor), ":", 2); len(parts) == 2 {
		if curTs, err := strconv.ParseInt(parts[0], 10, 64); err == nil {
			curClause := "(m.received_at, m.id) < (?, ?)"
			if whereSQL == "" {
				whereSQL = " WHERE " + curClause
			} else {
				whereSQL += " AND " + curClause
			}
			args = append(args, curTs, parts[1])
		}
	}

	limit := q.Limit
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}
	rows, err := db.Query(`SELECT `+selectCols+` FROM messages m`+whereSQL+` ORDER BY m.received_at DESC, m.id DESC LIMIT ?`, append(args, limit+1)...)
	if err != nil {
		return MessageListPage{}, err
	}
	defer rows.Close()
	var ids []string
	var lastTs int64
	var lastID string
	for rows.Next() {
		var id string
		var ts int64
		dest := []any{&id, &ts}
		if countWithPage {
			dest = append(dest, &total)
		}
		if err := rows.Scan(dest...); err != nil {
			return MessageListPage{}, err
		}
		ids = append(ids, id)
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
		nextCursor = fmt.Sprintf("%d:%s", lastTs, lastID)
	}
	items, err := loadMessageListItems(db, ids, blockRemoteImages)
	if err != nil {
		return MessageListPage{}, err
	}
	remote, err := computePageRemoteMore(db, q)
	if err != nil {
		return MessageListPage{}, err
	}
	return MessageListPage{
		Items: items, NextCursor: nextCursor, TotalCount: total,
		HasRemoteMore: remote.HasRemoteMore, RemoteTotalCount: remote.RemoteTotalCount,
	}, nil
}

func firstNonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}
