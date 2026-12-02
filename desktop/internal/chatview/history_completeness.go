package chatview

import (
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
)

type historyCompleteness struct {
	incomplete      bool
	remoteRemaining int
	accountIDs      []string
}

// computeHistoryCompleteness 检查与当前会话相关的账号在 inbox/sent/archive 上是否仍有未拉取的远端历史邮件。
func computeHistoryCompleteness(db *sql.DB, scopedAccountIDs []string, convAccountIDs []string) historyCompleteness {
	targetIDs := cleanAccountIDFilter(scopedAccountIDs)
	if len(targetIDs) == 0 {
		targetIDs = cleanAccountIDFilter(convAccountIDs)
	}
	query := `
		SELECT rm.account_id, rm.total_count, rm.oldest_uid, rm.history_exhausted,
		       (SELECT COUNT(1) FROM messages m WHERE m.remote_mailbox_id = rm.id)
		FROM remote_mailboxes rm
		WHERE rm.local_folder IN ('inbox', 'sent', 'archive')`
	var args []any
	if len(targetIDs) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(targetIDs)), ",")
		query += ` AND rm.account_id IN (` + ph + `)`
		for _, id := range targetIDs {
			args = append(args, id)
		}
	}
	rows, err := db.Query(query, args...)
	if err != nil {
		return historyCompleteness{}
	}
	defer rows.Close()

	var out historyCompleteness
	seenAcc := make(map[string]struct{})
	for rows.Next() {
		var accID string
		var total, oldest, exhausted, localCnt int
		if rows.Scan(&accID, &total, &oldest, &exhausted, &localCnt) != nil {
			continue
		}
		if exhausted == 0 && total > 0 && (oldest > 1 || total > localCnt) {
			out.incomplete = true
			if total > localCnt {
				out.remoteRemaining += total - localCnt
			}
			if _, ok := seenAcc[accID]; !ok {
				seenAcc[accID] = struct{}{}
				out.accountIDs = append(out.accountIDs, accID)
			}
		}
	}
	return out
}

// ResolveConversationPeerEmails 解析对话标识对应的全部对方邮箱（含联系人别名或群聊外部成员）。
func ResolveConversationPeerEmails(db *sql.DB, peerKey string) ([]string, error) {
	key := strings.TrimSpace(peerKey)
	idx := loadIdentityIndex(db)
	switch {
	case strings.HasPrefix(key, "contact:"):
		cid := strings.TrimPrefix(key, "contact:")
		c := idx.contactByID[cid]
		if c == nil {
			return nil, apperr.New(apperr.CodeNotFound, "未找到对应的联系人对话")
		}
		out := append([]string{c.primaryEmail}, c.aliases...)
		return dedupeLowerEmails(out), nil
	case strings.HasPrefix(key, "email:"):
		em := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(key, "email:")))
		if c, ok := idx.emailToContact[em]; ok {
			out := append([]string{c.primaryEmail}, c.aliases...)
			return dedupeLowerEmails(out), nil
		}
		if em == "" || !strings.Contains(em, "@") {
			return nil, apperr.New(apperr.CodeInvalidInput, "无效的对话邮箱标识")
		}
		return []string{em}, nil
	case strings.HasPrefix(key, "group:"):
		tid := strings.TrimPrefix(key, "group:")
		rows, err := db.Query(`
			SELECT DISTINCT mp.peer_email
			FROM message_participants mp
			JOIN messages m ON m.id = mp.message_id
			WHERE m.thread_id = ? AND m.folder <> 'drafts'`, tid)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var em string
			if rows.Scan(&em) == nil {
				norm := strings.ToLower(strings.TrimSpace(em))
				if _, isSelf := idx.selfEmails[norm]; !isSelf && strings.Contains(norm, "@") {
					out = append(out, norm)
				}
			}
		}
		return dedupeLowerEmails(out), nil
	default:
		return nil, apperr.New(apperr.CodeInvalidInput, "无效的对话标识")
	}
}

func cleanAccountIDFilter(ids []string) []string {
	var out []string
	seen := make(map[string]struct{}, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func dedupeLowerEmails(raw []string) []string {
	var out []string
	seen := make(map[string]struct{}, len(raw))
	for _, item := range raw {
		em := strings.ToLower(strings.TrimSpace(item))
		if em == "" || !strings.Contains(em, "@") {
			continue
		}
		if _, ok := seen[em]; ok {
			continue
		}
		seen[em] = struct{}{}
		out = append(out, em)
	}
	return out
}
