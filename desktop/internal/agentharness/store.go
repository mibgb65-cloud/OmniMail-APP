package agentharness

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

type AgentSessionDTO struct {
	Archived        bool   `json:"archived"`
	ID              string `json:"id"`
	Engine          string `json:"engine"`
	Title           string `json:"title"`
	RemoteSessionID string `json:"remoteSessionId"`
	KbDir           string `json:"kbDir"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt"`
}

type AgentTurnDTO struct {
	HasEarlier    bool                    `json:"hasEarlier,omitempty"`
	Progress      *CodexProgress          `json:"progress,omitempty"`
	Attachments   []AgentUploadAttachment `json:"attachments,omitempty"`
	ID            string                  `json:"id"`
	SessionID     string                  `json:"sessionId"`
	Role          string                  `json:"role"`
	SkillID       string                  `json:"skillId,omitempty"`
	Content       string                  `json:"content"`
	ReasoningText string                  `json:"reasoningText,omitempty"`
	ToolTraces    []ToolTraceItem         `json:"toolTraces"`
	Status        string                  `json:"status"`
	CreatedAt     int64                   `json:"createdAt"`
}

func newPrefixedID(prefix string) string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%d-%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(b))
}

func ListSessions(db *sql.DB, engine string) ([]AgentSessionDTO, error) {
	eng := strings.TrimSpace(engine)
	query := `SELECT id, engine, title, remote_session_id, kb_dir, created_at, updated_at,archived FROM agent_sessions`
	var args []any
	if eng != "" {
		query += ` WHERE engine = ?`
		args = append(args, eng)
	}
	query += ` ORDER BY updated_at DESC, rowid DESC`
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AgentSessionDTO, 0)
	for rows.Next() {
		var s AgentSessionDTO
		if err := rows.Scan(&s.ID, &s.Engine, &s.Title, &s.RemoteSessionID, &s.KbDir, &s.CreatedAt, &s.UpdatedAt, &s.Archived); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func CreateSession(db turnWriter, engine, title, kbDir string) (AgentSessionDTO, error) {
	now := time.Now().UnixMilli()
	if strings.TrimSpace(title) == "" {
		title = "新建智能体会话"
	}
	s := AgentSessionDTO{
		ID: newPrefixedID("agsess"), Engine: strings.TrimSpace(engine),
		Title: strings.TrimSpace(title), KbDir: strings.TrimSpace(kbDir),
		CreatedAt: now, UpdatedAt: now,
	}
	_, err := db.Exec(`INSERT INTO agent_sessions(id, engine, title, remote_session_id, kb_dir, created_at, updated_at) VALUES (?, ?, ?, '', ?, ?, ?)`,
		s.ID, s.Engine, s.Title, s.KbDir, s.CreatedAt, s.UpdatedAt)
	return s, err
}

func GetSession(db *sql.DB, sessionID string) (AgentSessionDTO, error) {
	var s AgentSessionDTO
	err := db.QueryRow(`SELECT id, engine, title, remote_session_id, kb_dir, created_at, updated_at,archived FROM agent_sessions WHERE id = ?`,
		strings.TrimSpace(sessionID)).Scan(&s.ID, &s.Engine, &s.Title, &s.RemoteSessionID, &s.KbDir, &s.CreatedAt, &s.UpdatedAt, &s.Archived)
	if err == sql.ErrNoRows {
		return AgentSessionDTO{}, apperr.New(apperr.CodeNotFound, "未找到对应的智能体会话")
	}
	return s, err
}

func UpdateSessionMeta(db *sql.DB, sessionID, title, remoteSessionID, kbDir string) error {
	now := time.Now().UnixMilli()
	_, err := db.Exec(`UPDATE agent_sessions SET title=?, remote_session_id=?, kb_dir=?, updated_at=? WHERE id=?`,
		strings.TrimSpace(title), strings.TrimSpace(remoteSessionID), strings.TrimSpace(kbDir), now, strings.TrimSpace(sessionID))
	return err
}

func DeleteSession(db *sql.DB, sessionID string) error {
	_, err := db.Exec(`DELETE FROM agent_sessions WHERE id = ?`, strings.TrimSpace(sessionID))
	return err
}

func InsertTurn(db *sql.DB, in AgentTurnDTO) (AgentTurnDTO, error) { return insertTurn(db, in) }

type turnWriter interface {
	Exec(string, ...any) (sql.Result, error)
}

func insertTurn(db turnWriter, in AgentTurnDTO) (AgentTurnDTO, error) {
	if in.ID == "" {
		in.ID = newPrefixedID("agturn")
	}
	if in.CreatedAt <= 0 {
		in.CreatedAt = time.Now().UnixMilli()
	}
	if in.Status == "" {
		in.Status = "completed"
	}
	if in.ToolTraces == nil {
		in.ToolTraces = []ToolTraceItem{}
	}
	attachments := in.Attachments
	if attachments == nil {
		attachments = []AgentUploadAttachment{}
	}
	tracesJSON, _ := json.Marshal(in.ToolTraces)
	attachmentsJSON, _ := json.Marshal(attachments)
	_, err := db.Exec(`INSERT INTO agent_turns(id, session_id, role, skill_id, content, reasoning_text, tool_traces_json, attachments_json, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.ID, in.SessionID, in.Role, in.SkillID, in.Content, in.ReasoningText, string(tracesJSON), string(attachmentsJSON), in.Status, in.CreatedAt)
	if err == nil {
		_, _ = db.Exec(`UPDATE agent_sessions SET updated_at=? WHERE id=?`, in.CreatedAt, in.SessionID)
	}
	return in, err
}

func UpdateTurnOutcome(db *sql.DB, turnID, content, reasoning string, traces []ToolTraceItem, status string) error {
	if traces == nil {
		traces = []ToolTraceItem{}
	}
	tracesJSON, _ := json.Marshal(traces)
	_, err := db.Exec(`UPDATE agent_turns SET content=?, reasoning_text=?, tool_traces_json=?, status=? WHERE id=?`,
		content, reasoning, string(tracesJSON), status, strings.TrimSpace(turnID))
	return err
}

const selectTurns = `SELECT id, session_id, role, skill_id, content, reasoning_text, tool_traces_json, status, created_at, progress_json, attachments_json
	FROM agent_turns WHERE session_id = ?`

func GetSessionTurns(db *sql.DB, sessionID string) ([]AgentTurnDTO, error) {
	return queryTurns(db, selectTurns+" ORDER BY created_at, rowid", strings.TrimSpace(sessionID))
}

func queryTurns(db *sql.DB, query string, args ...any) ([]AgentTurnDTO, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AgentTurnDTO, 0)
	for rows.Next() {
		var t AgentTurnDTO
		var rawTraces, rawProgress, rawAttachments string
		if err := rows.Scan(&t.ID, &t.SessionID, &t.Role, &t.SkillID, &t.Content, &t.ReasoningText, &rawTraces, &t.Status, &t.CreatedAt, &rawProgress, &rawAttachments); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(rawTraces), &t.ToolTraces) != nil || t.ToolTraces == nil {
			t.ToolTraces = []ToolTraceItem{}
		}
		if rawProgress != "" {
			_ = json.Unmarshal([]byte(rawProgress), &t.Progress)
		}
		if rawAttachments != "" {
			_ = json.Unmarshal([]byte(rawAttachments), &t.Attachments)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
