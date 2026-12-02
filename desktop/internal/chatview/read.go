package chatview

import (
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
	"omnimail/internal/mailrepair"
)

// CollectUnreadMailIDs 收集指定对话下所有未读邮件 ID，供已读状态同步与回写队列复用。
func CollectUnreadMailIDs(db *sql.DB, peerKey string, accountIDs []string) ([]string, error) {
	mailrepair.EnsureLegacyMailRepaired(db)
	idx := loadIdentityIndex(db)
	rawMsgs, _, _, _, err := loadConversationRawMessages(db, idx, strings.TrimSpace(peerKey), accountIDs)
	if err != nil {
		return nil, err
	}
	var unreadIDs []string
	for _, m := range rawMsgs {
		if m.unread != 0 {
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
