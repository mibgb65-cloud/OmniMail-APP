package chatview

import (
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

type conversationScope struct {
	key, threadID, primaryEmail string
	contact                     *contactProfile
	emails                      []string
}

func (s conversationScope) matchesPeer(cl msgClassification) bool {
	if s.contact != nil {
		return cl.peerKey == "contact:"+s.contact.id
	}
	return cl.peerKey == "email:"+s.primaryEmail
}

func resolveConversationScope(idx *identityIndex, peerKey string) (conversationScope, error) {
	s := conversationScope{key: strings.TrimSpace(peerKey)}
	if len(peerKey) > 4096 || strings.ContainsRune(s.key, 0) {
		return s, apperr.New(apperr.CodeInvalidInput, "无效的对话标识")
	}
	switch {
	case strings.HasPrefix(s.key, "group:"):
		s.threadID = strings.TrimSpace(strings.TrimPrefix(s.key, "group:"))
		if s.threadID != "" {
			return s, nil
		}
	case strings.HasPrefix(s.key, "contact:"):
		s.contact = idx.contactByID[strings.TrimPrefix(s.key, "contact:")]
		if s.contact == nil {
			return s, apperr.New(apperr.CodeNotFound, "未找到对应的联系人对话")
		}
	case strings.HasPrefix(s.key, "email:"):
		s.primaryEmail = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(s.key, "email:")))
		s.contact = idx.emailToContact[s.primaryEmail]
	}
	if s.contact != nil {
		s.primaryEmail = s.contact.primaryEmail
		s.emails = dedupeLowerEmails(append([]string{s.primaryEmail}, s.contact.aliases...))
	} else if s.primaryEmail != "" {
		s.emails = []string{s.primaryEmail}
	}
	if len(s.emails) == 0 {
		return s, apperr.New(apperr.CodeInvalidInput, "无效的对话标识")
	}
	return s, nil
}

func (s conversationScope) messageFilter(accountIDs []string, unread bool) (string, []any) {
	var where string
	var args []any
	if s.threadID != "" {
		where = `m.thread_id=?`
		args = append(args, s.threadID)
	} else {
		// 先按参与者索引选出符合任一别名的邮件，避免复制邮件及生成超长占位符列表。
		where = `m.id IN (SELECT mp.message_id FROM message_participants mp
			WHERE mp.peer_email IN (SELECT value FROM json_each(?)))`
		args = append(args, jsonValues(s.emails))
	}
	where += ` AND m.folder NOT IN ('drafts','trash','spam') AND (m.snooze_until=0 OR m.snooze_until<=?)`
	args = append(args, time.Now().UnixMilli())
	if unread {
		// 已读操作须先定位会话成员，不能扫描所有账户的未读邮件。
		where += ` AND +m.is_unread=1`
	}
	if ids := cleanAccountIDFilter(accountIDs); len(ids) > 0 {
		where += ` AND +m.account_id IN (SELECT value FROM json_each(?))`
		args = append(args, jsonValues(ids))
	}
	return where, args
}

func (s conversationScope) unreadIDsSQL(accountIDs []string) (string, []any) {
	where, args := s.messageFilter(accountIDs, true)
	return `SELECT m.id FROM messages m WHERE ` + where, args
}

func (s conversationScope) rowsSQL(accountIDs []string, unread bool) (string, []any) {
	where, args := s.messageFilter(accountIDs, unread)
	if unread {
		return `SELECT m.id,m.folder,m.sender_email,m.to_json,m.cc_json,COALESCE(d.is_automated,0),COALESCE(d.digest_ver,0)
			FROM messages m LEFT JOIN message_chat_digest d ON d.message_id=m.id WHERE ` + where, args
	}
	return `SELECT ` + chatHeaderColumns + `,` + chatDigestColumns + `,
		m.account_id,m.folder,m.sent_at,m.received_at,m.is_unread,m.is_starred,m.has_attachments
		FROM messages m LEFT JOIN message_chat_digest d ON d.message_id=m.id WHERE ` + where, args
}

func queryConversationRows(db *sql.DB, s conversationScope, accountIDs []string, unread bool) ([]rawChatMsg, error) {
	query, args := s.rowsSQL(accountIDs, unread)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rawChatMsg
	for rows.Next() {
		var m rawChatMsg
		var err error
		if unread {
			err = rows.Scan(&m.id, &m.folder, &m.senderEmail, &m.toJSON, &m.ccJSON, &m.autoSignal, &m.digestVer)
		} else {
			err = rows.Scan(append(headerDest(&m), &m.accountID, &m.folder, &m.sentAt, &m.receivedAt, &m.unread, &m.starred, &m.hasAtt)...)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
