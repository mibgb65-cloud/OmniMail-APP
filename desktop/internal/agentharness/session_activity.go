package agentharness

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

func SetSessionArchived(db *sql.DB, id string, archived bool) error {
	_, err := db.Exec(`UPDATE agent_sessions SET archived=?,updated_at=? WHERE id=?`, archived, time.Now().UnixMilli(), id)
	return err
}

// 运行中的确认、提问和可补充状态只在对应回合有效。
func SaveProgress(db *sql.DB, turnID string, progress CodexProgress) error {
	progress.CanSteer = false
	progress.Questions = nil
	progress.RequestID = ""
	progress.McpStatus = ""
	progress.ConnectionStage = ""
	if len(progress.Plan) == 0 && progress.Usage == nil {
		return nil
	}
	payload, err := json.Marshal(progress)
	if err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE agent_turns SET progress_json=? WHERE id=?`, string(payload), turnID)
	return err
}
func CleanupOrphanRunningTurns(db *sql.DB) {
	_, _ = db.Exec(`UPDATE agent_turns SET status = 'interrupted' WHERE status = 'running'`)
}

func InterruptRunningTurnsInSession(db *sql.DB, sessionID string) []string {
	sid := strings.TrimSpace(sessionID)
	if sid == "" {
		return nil
	}
	rows, err := db.Query(`SELECT id FROM agent_turns WHERE session_id = ? AND status = 'running'`, sid)
	if err != nil {
		return nil
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	_ = rows.Close()
	if len(ids) > 0 {
		_, _ = db.Exec(`UPDATE agent_turns SET status = 'interrupted' WHERE session_id = ? AND status = 'running'`, sid)
	}
	return ids
}
