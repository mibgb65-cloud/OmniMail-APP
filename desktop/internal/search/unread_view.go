package search

import (
	"slices"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
)

// 使用列表相同的条件，但不带分页游标，避免“当前视图”误标其他邮件或漏掉下一页。
func UnreadViewPredicate(q MailSearchQuery) (string, []any, error) {
	if q.ExactSender != nil {
		if _, err := q.ExactSender.normalized(); err != nil {
			return "", nil, err
		}
	}
	if len(q.Keyword) > 4096 || len(q.From) > 512 || len(q.To) > 512 || len(q.AccountIDs) > 64 || len(q.LabelIDs) > 64 || q.DateFrom < 0 || q.DateTo < 0 ||
		(!mailfolders.IsCustom(q.Folder) && !slices.Contains([]string{"", "all", "inbox", "starred", "snoozed", "sent", "drafts", "archive", "outbox", "scheduled", "spam", "trash"}, q.Folder)) ||
		!slices.Contains([]string{"", "all", "unread", "starred", "attachments"}, q.Tab) {
		return "", nil, apperr.New(apperr.CodeInvalidInput, "检索范围无效")
	}
	for _, ids := range [][]string{q.AccountIDs, q.LabelIDs} {
		for _, id := range ids {
			if len(id) == 0 || len(id) > 512 {
				return "", nil, apperr.New(apperr.CodeInvalidInput, "检索范围无效")
			}
		}
	}
	where, args := buildMessageWhere(q)
	return strings.TrimPrefix(where, " WHERE "), args, nil
}
