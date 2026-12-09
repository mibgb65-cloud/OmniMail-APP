package chatview

import (
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
	"omnimail/internal/mailsignal"
)

// CollectUnreadMailIDs 收集指定对话下所有未读邮件 ID，供已读状态同步与回写队列复用。
func CollectUnreadMailIDs(db *sql.DB, peerKey string, accountIDs []string) ([]string, error) {
	if err := validateChatFilterIDs(accountIDs); err != nil {
		return nil, err
	}
	idx := loadIdentityIndex(db)
	scope, err := resolveConversationScope(idx, peerKey)
	if err != nil {
		return nil, err
	}
	if scope.threadID != "" {
		query, args := scope.unreadIDsSQL(accountIDs)
		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		ids := make([]string, 0)
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, rows.Err()
	}
	rawMsgs, err := queryConversationRows(db, scope, accountIDs, true)
	if err != nil {
		return nil, err
	}
	var ambiguous []rawChatMsg
	unreadIDs := make([]string, 0, len(rawMsgs))
	for _, m := range rawMsgs {
		if !m.hasCurrentDigest() {
			m.autoSignal = mailsignal.IsAutomatedMailSignal(m.senderEmail, "", "", "")
		}
		cl := classifyMessage(idx, m)
		// 不去重：归档副本的标志必须与首选副本一起写回。
		if scope.matchesPeer(cl) {
			unreadIDs = append(unreadIDs, m.id)
		} else if cl.kind == "group" && !m.hasCurrentDigest() {
			// 只有多个外部联系人时，冷摘要中的自动信号才会改变会话归属。
			ambiguous = append(ambiguous, m)
		}
	}
	if err := resolveMissingSignals(db, ambiguous); err != nil {
		return nil, err
	}
	for _, m := range ambiguous {
		if scope.matchesPeer(classifyMessage(idx, m)) {
			unreadIDs = append(unreadIDs, m.id)
		}
	}
	return unreadIDs, nil
}

// BindContactAlias 为指定联系人绑定新邮箱别名；若该邮箱已存在独立联系人记录则自动合并。
func BindContactAlias(db *sql.DB, contactID, rawAliasEmail string) error {
	cid := strings.TrimSpace(contactID)
	email := strings.ToLower(strings.TrimSpace(rawAliasEmail))
	if cid == "" || !strings.Contains(email, "@") {
		return apperr.New(apperr.CodeInvalidInput, "请输入有效的备用邮箱地址")
	}
	var primaryEmail string
	if err := db.QueryRow(`SELECT LOWER(TRIM(email)) FROM contacts WHERE id = ?`, cid).Scan(&primaryEmail); err != nil {
		return apperr.New(apperr.CodeNotFound, "未找到目标联系人")
	}
	if strings.EqualFold(primaryEmail, email) {
		return nil
	}
	var existingContactID string
	if db.QueryRow(`SELECT id FROM contacts WHERE LOWER(TRIM(email)) = ?`, email).Scan(&existingContactID) == nil && existingContactID != "" && existingContactID != cid {
		_, err := contacts.BatchMergeContacts(db, []contacts.ContactMergeGroup{{
			PrimaryID:    cid,
			DuplicateIDs: []string{existingContactID},
		}})
		return err
	}
	_, err := db.Exec(`INSERT OR REPLACE INTO contact_aliases(email, contact_id) VALUES (?, ?)`, email, cid)
	return err
}
