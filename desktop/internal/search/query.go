package search

import (
	"context"
	"database/sql"
	"strings"

	"omnimail/internal/mailrepair"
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
	if q.ExactSender != nil {
		sender, err := q.ExactSender.normalized()
		if err != nil {
			return " WHERE 0", nil
		}
		wheres = append(wheres, "lower(trim(m.sender_email))=? AND trim(m.sender_name)=?")
		args = append(args, sender.Email, sender.Name)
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
		if q.MetadataOnly {
			predicate, values := literalTerm(st, false)
			wheres = append(wheres, predicate)
			args = append(args, values...)
		} else {
			like := "%" + st + "%"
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
	if q.GroupBySender || q.ExactSender != nil {
		// 旧库首次修复可能会改写发件人，先修复再确定本页的聚合范围。
		mailrepair.EnsureLegacyMailRepaired(db)
	}
	whereSQL, args := buildMessageWhere(q)
	// 短词无法使用 trigram。第一页用同一次正文扫描取得匹配总数和页面，避免重读大邮件。
	countWithPage := q.Cursor == "" && strings.Contains(whereSQL, "m.body_text LIKE")
	var total int
	if !countWithPage {
		if err := db.QueryRow(messageCountSQL(q, whereSQL), args...).Scan(&total); err != nil {
			return MessageListPage{}, err
		}
	}
	page, err := messagePage(context.Background(), db, q, whereSQL, args, blockRemoteImages, countWithPage)
	if err != nil {
		return MessageListPage{}, err
	}
	if !countWithPage {
		page.TotalCount = total
	}
	remote, err := computePageRemoteMore(db, q)
	if err != nil {
		return MessageListPage{}, err
	}
	page.HasRemoteMore = remote.HasRemoteMore
	page.RemoteTotalCount = remote.RemoteTotalCount
	return page, nil
}

func firstNonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}
