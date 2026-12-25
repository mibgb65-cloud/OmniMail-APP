package ai

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

type ChatArchivePage struct {
	Turns  []AiChatTurn `json:"turns"`
	Before int64        `json:"before"`
}

func validChatMailID(id string) bool {
	return strings.TrimSpace(id) != "" && len(id) <= 512 && utf8.ValidString(id)
}

// 同一条查询读取归档和首页的快照。历史只允许完整且共享范围相同的一问一答参与推理。
func visitChatHistory(ctx context.Context, db MailReader, mailID string, scope mailSharingScope, visit func(AiChatTurn, storedChatTurn)) error {
	if !scope.History {
		return nil
	}
	rows, err := db.QueryContext(ctx, `SELECT turns FROM (
		SELECT chat_turns_json AS turns, 1 AS recent, 0 AS seq FROM ai_insights WHERE message_id = ?
		UNION ALL SELECT turns_json, 0, id FROM ai_chat_archive WHERE message_id = ?
		ORDER BY recent DESC, seq DESC)`, mailID, mailID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var turns []storedChatTurn
		if err := json.Unmarshal([]byte(raw), &turns); err != nil {
			return err
		}
		for i := len(turns) - 2; i >= 0; i -= 2 {
			q, a := turns[i], turns[i+1]
			if q.Role == "user" && a.Role == "assistant" && q.matchesScope(scope) && a.matchesScope(scope) &&
				strings.TrimSpace(q.Content) != "" && strings.TrimSpace(a.Content) != "" {
				visit(q.AiChatTurn, a)
			}
		}
	}
	return rows.Err()
}

func ReadChatArchive(ctx context.Context, sess *profilemgr.Session, mailID string, before int64, override bool) (ChatArchivePage, error) {
	if !validChatMailID(mailID) || before < 0 {
		return ChatArchivePage{}, apperr.New(apperr.CodeInvalidInput, "邮件标识或翻页参数无效")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if _, err := loadGuardedMail(ctx, sess.DB, settings, mailID, false, override); err != nil {
		return ChatArchivePage{}, err
	}
	rows, err := sess.DB.QueryContext(ctx, `SELECT id, turns_json FROM ai_chat_archive
		WHERE message_id = ? AND (? = 0 OR id < ?) ORDER BY id DESC LIMIT 11`, mailID, before, before)
	if err != nil {
		return ChatArchivePage{}, err
	}
	defer rows.Close()
	page := ChatArchivePage{Turns: []AiChatTurn{}}
	var oldest int64
	for rows.Next() {
		if len(page.Turns) >= 20 {
			page.Before = oldest
			break
		}
		var raw string
		if err := rows.Scan(&oldest, &raw); err != nil {
			return ChatArchivePage{}, err
		}
		var pair []AiChatTurn
		if json.Unmarshal([]byte(raw), &pair) != nil || len(pair) != 2 {
			return ChatArchivePage{}, errors.New("无法读取历史问答")
		}
		page.Turns = append(page.Turns, pair[1], pair[0])
	}
	slices.Reverse(page.Turns)
	return page, rows.Err()
}
