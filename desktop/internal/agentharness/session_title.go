package agentharness

import (
	"database/sql"
	"strings"
)

func DeriveSessionTitle(prompt string) string {
	cleaned := strings.TrimSpace(prompt)
	if strings.HasPrefix(cleaned, "/") {
		if idx := strings.IndexAny(cleaned, " \n\t"); idx > 0 {
			cleaned = strings.TrimSpace(cleaned[idx+1:])
		}
	}
	runes := []rune(cleaned)
	if len(runes) == 0 {
		return "智能体协同会话"
	}
	if len(runes) > 28 {
		return string(runes[:28]) + "…"
	}
	return string(runes)
}

// 预建的 Omni AI 对话可能仍用占位标题。只在展示时从首条用户消息取标题，保留任务名和用户改名。
const sessionSelect = `SELECT id, engine, title, remote_session_id, kb_dir, created_at, updated_at, archived,
 coalesce((SELECT task_id FROM agent_automation_runs WHERE session_id=agent_sessions.id AND session_id<>'' LIMIT 1),''),
 CASE WHEN engine='omni' AND title='新建智能体会话' THEN
 (SELECT substr(content,1,160) FROM agent_turns WHERE session_id=agent_sessions.id AND role='user' ORDER BY created_at,rowid LIMIT 1) END
 FROM agent_sessions`

func (s *AgentSessionDTO) scan(row interface{ Scan(...any) error }) error {
	var first sql.NullString
	err := row.Scan(&s.ID, &s.Engine, &s.Title, &s.RemoteSessionID, &s.KbDir, &s.CreatedAt, &s.UpdatedAt, &s.Archived, &s.AutomationID, &first)
	if err == nil && s.AutomationID == "" && first.String != "" {
		s.Title = DeriveSessionTitle(first.String)
	}
	return err
}
