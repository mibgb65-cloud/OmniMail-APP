package omniagent

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/automation"
)

type Submission struct {
	Session         agentharness.AgentSessionDTO
	User, Assistant agentharness.AgentTurnDTO
	Run             *Run
	New             bool
}

func Load(db sourceDB, id string) (*Run, error) {
	r := &Run{ID: id}
	var raw string
	err := db.QueryRow(`SELECT r.session_id,r.user_id,r.scope,r.target,r.seq,r.status,r.checkpoint,q.content,q.skill_id
 FROM omni_runs r JOIN agent_turns q ON q.id=r.user_id WHERE r.id=?`, id).Scan(&r.Session, &r.UserID, &r.Scope, &r.Target, &r.Seq, &r.Status, &raw, &r.Prompt, &r.Skill)
	if err != nil || json.Unmarshal([]byte(raw), &r.State) != nil {
		return nil, ErrStale
	}
	r.Traces = r.Progress.Trace
	return r, nil
}

func Existing(db *sql.DB, submission, fingerprint string) (*Submission, error) {
	var id string
	err := db.QueryRow(`SELECT id FROM omni_runs WHERE submission=?`, submission).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r, err := Load(db, id)
	if err != nil || r.Fingerprint != fingerprint {
		return nil, ErrStale
	}
	s, err := agentharness.GetSession(db, r.Session)
	if err != nil {
		return nil, err
	}
	user, assistant, err := agentharness.GetTurnPair(db, s.ID, r.UserID, r.ID)
	if err != nil {
		return nil, err
	}
	return &Submission{Session: s, Run: r, User: user, Assistant: assistant}, nil
}

func insert(db *sql.DB, session agentharness.AgentSessionDTO, submission string, r *Run) (*Submission, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if session.ID == "" {
		session, err = agentharness.CreateSession(tx, "omni", session.Title, "")
		if err != nil {
			return nil, err
		}
	}
	var user, assistant agentharness.AgentTurnDTO
	if r.Background {
		if _, err = tx.Exec(`UPDATE automation_activity SET provider=?,model=?,effort=? WHERE run_id=(SELECT id FROM agent_automation_runs WHERE turn_id=?)`, r.RunProvider, r.RunModel, r.Progress.Effort, r.ID); err != nil {
			return nil, err
		}
		user.ID, assistant.ID = r.UserID, r.ID
		var active bool
		err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_automation_runs WHERE session_id=? AND turn_id=? AND status='running')`, session.ID, r.ID).Scan(&active)
		if err != nil || !active {
			return nil, ErrStale
		}
	} else {
		user, assistant, err = agentharness.BeginTurnTx(tx, session.ID, r.Skill, r.Prompt, uploadAttachments(r.Sources))
		if err != nil {
			return nil, err
		}
	}
	r.ID, r.UserID, r.Session, r.Status = assistant.ID, user.ID, session.ID, "running"
	r.Progress.StartedAt = time.Now().UnixMilli()
	initial := r.Progress
	// 工具可能在提交响应序列化前标记资料已读。初始快照和运行器各自持有一份。
	initial.Sources = slices.Clone(r.Progress.Sources)
	assistant.Progress = &agentharness.CodexProgress{Omni: &initial}
	progress, err := json.Marshal(assistant.Progress)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(`UPDATE agent_turns SET progress_json=? WHERE id=?`, string(progress), assistant.ID); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(r.State)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(`INSERT INTO omni_runs(id,session_id,user_id,submission,scope,target,status,seq,checkpoint,updated_at)
  VALUES(?,?,?,?,?,?,'running',0,?,?)`, assistant.ID, session.ID, user.ID, submission, r.Scope, r.Target, string(raw), time.Now().UnixMilli())
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &Submission{session, user, assistant, r, true}, nil
}

func (rt Runtime) save(r *Run, status, text string) error {
	tx, err := rt.Session.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	r.Progress.Seq = r.Seq + 1
	r.Progress.Trace = r.Traces
	r.updateActivity(status, now)
	checkpoint := r.checkpoint()
	memory := ""
	if status == "completed" || status == "failed" || status == "cancelled" {
		checkpoint = State{ChatModel: r.ChatModel, Binding: r.Binding, Access: r.Access, Trial: r.Trial, Background: r.Background, FingerprintScope: r.Scope, MemoryScope: r.MemoryScope, Progress: r.Progress, Fingerprint: r.Fingerprint, Sources: r.Sources, Extra: r.Extra, Calendars: r.Calendars, Materials: r.Materials, History: r.History, Private: r.Private, Sensitive: r.Sensitive, Excluded: r.Excluded}
		if status == "completed" {
			if r.Remember {
				checkpoint.OpenedRef = r.OpenedRef
				checkpoint.PageHash = rt.keepPage(r)
				if r.Followup != nil {
					f := *r.Followup
					f.Page = nil
					checkpoint.Followup = &f
				}
			}
			checkpoint.Plans = r.Plans
			checkpoint.MatchedAt = r.MatchedAt
			checkpoint.MatchedFolders = r.MatchedFolders
			checkpoint.WorkspaceFiles = r.WorkspaceFiles
		}
		if status == "completed" && !r.Excluded && r.Remember && !r.Private && !r.Progress.Partial {
			memory = ai.AgentHistoryEntry(r.Prompt, text, r.Trace)
		}
	}
	raw, err := json.Marshal(checkpoint)
	if err != nil {
		return err
	}
	// 用过临时扩大授权的结果不能作为后续会话的上下文。
	key := r.Scope
	if status == "completed" && (r.Private || r.Progress.Partial) {
		key = "private-" + r.ID
	}
	res, err := tx.Exec(`UPDATE omni_runs SET seq=seq+1,status=?,scope=?,checkpoint=?,memory=?,updated_at=? WHERE id=? AND seq=? AND status=?`,
		status, key, string(raw), memory, now, r.ID, r.Seq, r.Status)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrStale
	}
	progress, _ := json.Marshal(agentharness.CodexProgress{Omni: &r.Progress})
	traces, _ := json.Marshal(r.Traces)
	_, err = tx.Exec(`UPDATE agent_turns SET status=?,content=?,progress_json=?,tool_traces_json=? WHERE id=?`, status, text, string(progress), string(traces), r.ID)
	if err != nil {
		return err
	}
	if r.Background {
		err = automation.AgentState(tx, r.ID, status, r.Excluded && status == "completed")
		if err != nil {
			return err
		}
	}
	if step := r.step; step != nil {
		_, err = tx.Exec(`INSERT INTO omni_steps(run_id,seq,call_id,tool,status,created_at) VALUES(?,?,?,?,?,?)`, r.ID, r.Seq+1, step.CallID, step.ToolName, step.Status, now)
		if err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	r.step = nil
	r.Seq++
	r.Status = status
	if status == "completed" || status == "failed" || status == "cancelled" {
		rt.WorkspaceReads.forget(r.ID)
	}
	if rt.Notify != nil {
		rt.Notify(r, text)
	}
	return nil
}
