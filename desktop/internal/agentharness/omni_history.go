package agentharness

import (
	"database/sql"
	"errors"
	"slices"
)

// 幂等重试只读取原请求的两条消息，即使该轮已不在最新一页。
func GetTurnPair(db *sql.DB, sessionID, userID, assistantID string) (AgentTurnDTO, AgentTurnDTO, error) {
	turns, err := queryTurns(db, selectTurns+" AND id IN (?,?) ORDER BY rowid", sessionID, userID, assistantID)
	if err != nil {
		return AgentTurnDTO{}, AgentTurnDTO{}, err
	}
	if len(turns) != 2 || turns[0].ID != userID || turns[1].ID != assistantID {
		return AgentTurnDTO{}, AgentTurnDTO{}, errors.New("会话记录已变化，请重新打开会话")
	}
	return turns[0], turns[1], nil
}

// 侧栏只取一页可见消息。记忆检索使用独立的历史范围。
// 旧消息可能拥有相同的毫秒时间，分页与完整历史都按写入顺序消除歧义。
func GetOmniHistory(db *sql.DB, sessionID, beforeID string) ([]AgentTurnDTO, error) {
	const pageSize = 40
	if sessionID == "" || len(sessionID) > 160 || len(beforeID) > 160 {
		return nil, errors.New("会话或消息标识无效")
	}
	session, err := GetSession(db, sessionID)
	if err != nil {
		return nil, err
	}
	if session.Engine != "omni" {
		return nil, errors.New("请选择 Omni AI 会话")
	}
	query, args := selectTurns, []any{session.ID}
	if beforeID != "" {
		var created, row int64
		err = db.QueryRow(`SELECT created_at, rowid FROM agent_turns WHERE session_id=? AND id=?`, session.ID, beforeID).Scan(&created, &row)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("会话记录已变化，请重新打开会话")
		}
		if err != nil {
			return nil, err
		}
		query += " AND (created_at, rowid) < (?, ?)"
		args = append(args, created, row)
	}
	turns, err := queryTurns(db, query+" ORDER BY created_at DESC, rowid DESC LIMIT ?", append(args, pageSize+1)...)
	if err != nil {
		return nil, err
	}
	if len(turns) > pageSize {
		turns = turns[:pageSize]
		// 保持问答成对出现，避免单独展示前一页的最后一个回复。
		if turns[pageSize-1].Role == "assistant" {
			turns = turns[:pageSize-1]
		}
		turns[len(turns)-1].HasEarlier = true
	}
	slices.Reverse(turns)
	return turns, nil
}
