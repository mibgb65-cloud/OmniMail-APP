// Package omniagent 在当前工作空间中通过 Eino ADK 调度受控的 Omni AI 工具。
package omniagent

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

const MaxActive = 120 * time.Second

var (
	ErrStale = errors.New("任务状态已变化，请刷新后再试")
	ErrScope = errors.New("资料或共享设置已变化，请重新选择资料后提问")
	ErrBusy  = errors.New("请先完成或停止当前任务")
)

type Run struct {
	ID, Session, UserID, Prompt, Skill, Target, Scope, Status string
	Seq                                                       int
	HadEnded                                                  bool
	workspaceTools                                            map[string]workspaceTool
	lastRead                                                  readRecord
	step                                                      *agentharness.ToolTraceItem
	resolved                                                  resolution
	State
}

// 检查点只在等待、恢复及执行时保存。完成后只留下界面快照和可复核的来源。
type State struct {
	WorkspaceFiles    []WorkspaceFile            `json:",omitempty"`
	Drafts            map[string]draftState      `json:",omitempty"`
	AddressHashes     []string                   `json:",omitempty"`
	ApprovalVersion   string                     `json:",omitempty"`
	PendingWrite      string                     `json:",omitempty"`
	MatchedFolders    map[string]string          `json:",omitempty"`
	MatchedAt         map[string]int64           `json:",omitempty"`
	WorkspaceSnapshot json.RawMessage            `json:",omitempty"`
	Plans             map[string]automation.Task `json:",omitempty"`
	Semantic          string                     `json:",omitempty"`
	Excluded          bool                       `json:",omitempty"`
	Background        bool
	NoStream          bool  `json:",omitempty"`
	SearchAsOf        int64 `json:",omitempty"`
	Remember          bool
	Progress          agentharness.OmniProgress
	Sources           []Source
	Extra             []Source
	Calendars         []calendarCheck
	Materials         map[string]string
	History           bool
	Rounds            []ai.AgentResponse
	Reads             map[int]readRecord
	FreshProtocol     bool
	Prepared          bool
	Context           string
	Trace             string
	Denied            map[string]bool
	Elapsed           time.Duration
	Sensitive         bool
	SensitiveApproved bool
	Private           bool
	FingerprintScope  string
	Fingerprint       string
	Traces            []agentharness.ToolTraceItem
}

type Runtime struct {
	WorkspaceReads *WorkspaceReads
	Workspace      Workspace
	Session        *profilemgr.Session
	Notify         func(*Run, string)
	ReadFile       func(context.Context, string, string, string, string) (string, string, error)
}

func digest(value any) string {
	data, _ := json.Marshal(value)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func target(cfg ai.ProviderConfig) string {
	return digest([]string{"v1", cfg.Provider, cfg.BaseURL, cfg.Model, digest(cfg.APIKey)})
}

func scope(settings config.AppSettings, cfg ai.ProviderConfig, r *Run) string {
	return digest([]any{target(cfg), ai.AgentSharing(settings), settings.OmniRevision, settings.OmniMemory, settings.AiRequireConfirmEachTime, settings.AgentKnowledgeDir, r.History, r.Sources})
}

func Probe(sess *profilemgr.Session, s config.AppSettings) agentharness.EngineStatusDTO {
	cfg, err := ai.AgentProvider(sess, s)
	st := agentharness.EngineStatusDTO{ID: "omni", Name: "Omni AI", Builtin: true, Ready: err == nil, DefaultModel: s.AiModel, ProtocolLabel: s.AiProvider, Models: []agentharness.EngineModelOptionDTO{}}
	if err != nil {
		st.StatusSummary = err.Error()
		return st
	}
	st.ToolMode = toolMode(sess.DB, target(cfg))
	st.StatusSummary = cfg.Model
	var usedCLI bool
	if sess.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_sessions WHERE engine<>'omni')`).Scan(&usedCLI) == nil {
		st.Preferred = !s.AgentEngineChosen && !usedCLI && s.AgentActiveEngine == "omni"
	}
	return st
}

func toolMode(db *sql.DB, key string) string {
	var mode string
	if db.QueryRow(`SELECT mode FROM omni_models WHERE target=?`, key).Scan(&mode) == nil {
		return mode
	}
	return "unknown"
}

func setMode(db *sql.DB, key, mode string) error {
	_, err := db.Exec(`INSERT OR REPLACE INTO omni_models(target,mode) VALUES(?,?)`, key, mode)
	return err
}

func Busy(db *sql.DB, session string) bool {
	var busy bool
	err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM omni_runs WHERE session_id=? AND status IN ('running','waiting_permission','waiting_input','interrupted'))`, session).Scan(&busy)
	return err != nil || busy
}

func Recover(db *sql.DB) {
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	// 恢复时使同一步迟到的所有预览失效。历史、检查点和决定校验共用新序号。
	if _, err = tx.Exec(`UPDATE agent_turns SET status='interrupted',
        progress_json=json_set(progress_json,'$.omni.seq',r.seq+1)
        FROM omni_runs r WHERE agent_turns.id=r.id AND r.status='running'`); err != nil {
		return
	}
	if _, err = tx.Exec(`UPDATE omni_runs SET status='interrupted',seq=seq+1,
        checkpoint=json_set(checkpoint,'$.Progress.seq',seq+1) WHERE status='running'`); err == nil {
		_ = tx.Commit()
	}
}
