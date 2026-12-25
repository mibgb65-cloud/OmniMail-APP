package search

import (
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailrepair"
)

func GetThreadDetail(db *sql.DB, idOrThreadID string, blockRemoteImages bool) (MailItemDTO, error) {
	mailrepair.EnsureLegacyMailRepaired(db)
	var msgID string
	err := db.QueryRow(`SELECT id FROM messages WHERE id = ? LIMIT 1`, idOrThreadID).Scan(&msgID)
	if err != nil {
		err = db.QueryRow(`
			SELECT id FROM messages
			WHERE thread_id = ?
			ORDER BY CASE WHEN folder = 'archive' THEN 1 ELSE 0 END ASC, received_at DESC
			LIMIT 1
		`, idOrThreadID).Scan(&msgID)
	}
	if err != nil || msgID == "" {
		return MailItemDTO{}, apperr.New(apperr.CodeNotFound, "未找到对应的邮件或会话记录")
	}
	return GetMessageItem(db, msgID, true, blockRemoteImages)
}

// ScopedThreadAnchor 只定位可读的原信，不加载正文。审批和读取使用同一套邮箱选择规则。
func ScopedThreadAnchor(db *sql.DB, target string, allowedIDs []string) (string, string, error) {
	notFound := apperr.New(apperr.CodeNotFound, "未找到可访问的邮件或会话")
	if len(allowedIDs) == 0 {
		return "", "", notFound
	}
	params := make([]any, 0, len(allowedIDs)+3)
	params = append(params, target, target)
	for _, id := range allowedIDs {
		params = append(params, id)
	}
	params = append(params, target)
	ph := strings.Repeat("?,", len(allowedIDs)-1) + "?"
	var msgID, accountID string
	err := db.QueryRow(`SELECT id, account_id FROM messages
		WHERE (id=? OR thread_id=?) AND account_id IN (`+ph+`)
		ORDER BY CASE WHEN id=? THEN 0 ELSE 1 END,
		         CASE WHEN folder='archive' THEN 1 ELSE 0 END, received_at DESC LIMIT 1`, params...).Scan(&msgID, &accountID)
	if err == sql.ErrNoRows {
		return "", "", notFound
	}
	return msgID, accountID, err
}

// GetScopedThreadDetail 在读取正文前限定锚点，并按锚点账号对会话成员去重；
// 导入或同步后，不同邮箱的记录可能共享会话 ID，不能先合并再检查。
func GetScopedThreadDetail(db *sql.DB, target string, allowedIDs []string) (MailItemDTO, error) {
	msgID, accountID, err := ScopedThreadAnchor(db, target, allowedIDs)
	if err != nil {
		return MailItemDTO{}, err
	}
	detail, err := getMessageItem(db, msgID, true, true, accountID)
	if err == sql.ErrNoRows {
		return MailItemDTO{}, apperr.New(apperr.CodeNotFound, "未找到可访问的邮件或会话")
	}
	return detail, err
}
