package agentharness

import (
	"database/sql"
	"time"
)

func ForkSession(db *sql.DB, parent AgentSessionDTO, remote, kb string) (AgentSessionDTO, error) {
	now := time.Now().UnixMilli()
	child := AgentSessionDTO{ID: newPrefixedID("agsess"), Engine: parent.Engine, RemoteSessionID: remote, Title: parent.Title + " · 分支", KbDir: kb, CreatedAt: now, UpdatedAt: now}
	tx, err := db.Begin()
	if err != nil {
		return AgentSessionDTO{}, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`INSERT INTO agent_sessions (id,engine,title,remote_session_id,kb_dir,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		child.ID, child.Engine, child.Title, remote, kb, now, now); err != nil {
		return AgentSessionDTO{}, err
	}
	if _, err = tx.Exec(`INSERT INTO agent_turns(id,session_id,role,skill_id,content,reasoning_text,tool_traces_json,attachments_json,status,created_at,progress_json)
 SELECT 'agturn-'||lower(hex(randomblob(16))),?,role,skill_id,content,reasoning_text,tool_traces_json,attachments_json,status,created_at,progress_json
 FROM agent_turns WHERE session_id=? ORDER BY created_at,rowid`, child.ID, parent.ID); err != nil {
		return AgentSessionDTO{}, err
	}
	return child, tx.Commit()
}
