package search

import (
	"context"
	"database/sql"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
)

// ListLocalMailbox 在获准的账号内按页查询。与最近邮件检索共用字面匹配，
// 避免遗漏正文未建索引的邮件。独立的文件夹、标签和星标条件取交集。
func ListLocalMailbox(ctx context.Context, db *sql.DB, q MailSearchQuery) (MessageListPage, error) {
	if len(q.AccountIDs) == 0 {
		return MessageListPage{}, nil
	}
	if q.Cursor != "" {
		stamp, id, _ := strings.Cut(strings.TrimPrefix(q.Cursor, "asc:"), ":")
		if _, err := strconv.ParseInt(stamp, 10, 64); err != nil || id == "" || q.Ascending != strings.HasPrefix(q.Cursor, "asc:") {
			return MessageListPage{}, apperr.New(apperr.CodeInvalidInput, "翻页位置无效，请从第一页开始检索")
		}
	}
	terms := strings.Fields(q.Keyword)
	// 复用列表的账号、文件夹、附件、时间和星标条件。以下单独处理检索词与操作符。
	q.Keyword = ""
	q.IncludeAllFolders = true
	where, args := buildMessageWhere(q)
	where += " AND m.ai_blocked=0 AND m.folder NOT IN ('trash','spam')"
	if q.MailboxFilter != nil {
		filter, values, err := q.MailboxFilter.predicate(!q.MetadataOnly)
		if err != nil {
			return MessageListPage{}, err
		}
		where += filter
		args = append(args, values...)
	}
	for _, token := range terms {
		parsed := ParseKeywordOperators(token)
		if parsed.HasAttachment != nil {
			where += " AND m.has_attachments=1"
		}
		if parsed.OnlyStarred {
			where += " AND m.is_starred=1"
		}
		if parsed.OnlyUnread {
			where += " AND m.is_unread=1"
		}
		switch parsed.Folder {
		case "", "all":
		case "starred":
			where += " AND m.is_starred=1"
		default:
			where += " AND m.folder=?"
			args = append(args, parsed.Folder)
		}
		if parsed.LabelName != "" {
			where += ` AND EXISTS(SELECT 1 FROM message_labels ml JOIN labels l ON l.id=ml.label_id
    WHERE ml.message_id=m.id AND l.name=? COLLATE NOCASE)`
			args = append(args, parsed.LabelName)
		}
		if parsed.From != "" {
			predicate, values := mailboxSender(parsed.From)
			where += " AND " + predicate
			args = append(args, values...)
		}
		if parsed.To != "" {
			like := "%" + escapeLike.Replace(parsed.To) + "%"
			where += ` AND (m.to_json LIKE ? ESCAPE '\' OR m.cc_json LIKE ? ESCAPE '\' OR m.bcc_json LIKE ? ESCAPE '\')`
			args = append(args, like, like, like)
		}
		for _, term := range parsed.FreeTerms {
			predicate, values := literalTerm(term, !q.MetadataOnly)
			where += " AND " + predicate
			args = append(args, values...)
		}
	}
	return messagePage(ctx, db, q, where, args, true, false)
}
