package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/config"
)

// 会话与单封问答共享记忆整理器。先按已复核的资料版本过滤，再进行候选选择。
type AgentMemory struct {
	Context   string
	Trace     string
	Recall    []AiChatTurn
	Notes     []ChatMemoryNote
	Summary   string
	LocalOnly bool
	Count     int
}

func AgentHistoryEntry(question, answer, raw string) string {
	var trace chatTrace
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &trace)
	}
	trace.Highlight = chatHighlight(question, answer)
	encoded, _ := json.Marshal(trace)
	return string(encoded)
}

func agentHistory(ctx context.Context, db *sql.DB, session, scope string) historyReader {
	return func(visit func(AiChatTurn, storedChatTurn)) error {
		rows, err := db.QueryContext(ctx, `SELECT q.id,q.content,a.id,a.content,r.memory FROM omni_runs r
   JOIN agent_turns q ON q.id=r.user_id JOIN agent_turns a ON a.id=r.id
   WHERE r.session_id=? AND coalesce(json_extract(r.checkpoint,'$.MemoryScope'),r.scope)=?
     AND r.status='completed' AND a.content<>'' AND r.scope NOT LIKE 'cleared-%'
     AND coalesce(json_extract(r.checkpoint,'$.Private'),0)=0
     AND coalesce(json_extract(r.checkpoint,'$.Sensitive'),0)=0
     AND coalesce(json_extract(r.checkpoint,'$.Excluded'),0)=0
     AND coalesce(json_extract(r.checkpoint,'$.Progress.partial'),0)=0
   ORDER BY r.rowid DESC`, session, scope)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			q := AiChatTurn{Role: "user"}
			a := storedChatTurn{AiChatTurn: AiChatTurn{Role: "assistant"}}
			var memory string
			if err = rows.Scan(&q.ID, &q.Content, &a.ID, &a.Content, &memory); err != nil {
				return err
			}
			if memory != "" {
				if json.Unmarshal([]byte(memory), &a.Memory) == nil && a.Memory != nil {
					a.Highlight = a.Memory.Highlight
				}
			}
			visit(q, a)
		}
		return rows.Err()
	}
}

// 整理与检索合用一次请求。回调由运行器负责预算、取消和出站确认。
func RecallAgent(ctx context.Context, db *sql.DB, session, scope, question string, ask func(AgentRequest) (AgentResponse, error)) (AgentMemory, error) {
	read := agentHistory(ctx, db, session, scope)
	m, err := collectMemory(question, true, read)
	if err != nil {
		return AgentMemory{}, err
	}
	out := AgentMemory{Count: m.Total}
	if m.needsRecall() && ask != nil {
		out.LocalOnly = true
		input, allowed, through := m.semanticInput(question)
		if input != "" {
			reply, e := ask(AgentRequest{System: semanticInstruction, User: input})
			var plan recallPlan
			if e == nil && json.Unmarshal([]byte(strings.TrimSpace(reply.Text)), &plan) == nil {
				trace := m.applyRecall(read, question, true, allowed, through, plan)
				raw, _ := json.Marshal(trace)
				out.Trace = string(raw)
				out.LocalOnly = trace.LocalOnly
			}
		}
	}
	out.Recall = m.Related
	out.Notes, out.Summary = m.Notes, m.Summary
	out.Context = agentContext(m)
	return out, nil
}

func AgentSharing(s config.AppSettings) string {
	data, _ := json.Marshal(sharingScope(s))
	return string(data)
}

func SelectedChat(ctx context.Context, db *sql.DB, s config.AppSettings, id, question string) (string, error) {
	if !s.AiIncludeChatHistory {
		return "", nil
	}
	m, err := buildChatMemory(ctx, db, id, sharingScope(s), question, true)
	if err != nil {
		return "", err
	}
	var text strings.Builder
	for _, turn := range m.Recent {
		fmt.Fprintf(&text, "\n%s · %s", turn.Role, turn.Content)
	}
	return chatBookends(m.background()+text.String(), 3500), nil
}
