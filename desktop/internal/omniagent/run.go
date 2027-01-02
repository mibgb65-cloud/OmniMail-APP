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

type Request struct {
	AutoSelected                     bool
	ApprovalMode, Effort             string
	WorkspaceSnapshot                json.RawMessage
	Automatic                        *Automatic
	Submission, Prompt, Skill, Model string
	Sources                          []Source
	IncludeChat                      bool
	Session                          agentharness.AgentSessionDTO
}

type Run struct {
	RunProvider, RunModel                                     string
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
	ChatModel           string                     `json:",omitempty"`
	Binding             *BoundModel                `json:",omitempty"`
	Access              string                     `json:",omitempty"`
	Trial               bool                       `json:",omitempty"`
	AskingMail          bool                       `json:",omitempty"`
	OpenedRef           string                     `json:",omitempty"`
	ReviewAnswer        bool                       `json:",omitempty"`
	RecallID            string                     `json:",omitempty"`
	AutoMail            bool                       `json:",omitempty"`
	Followup            *mailFollowup              `json:",omitempty"`
	WorkspaceFiles      []WorkspaceFile            `json:",omitempty"`
	Drafts              map[string]draftState      `json:",omitempty"`
	AddressHashes       []string                   `json:",omitempty"`
	ApprovalVersion     string                     `json:",omitempty"`
	PendingWrite        string                     `json:",omitempty"`
	MatchedFolders      map[string]string          `json:",omitempty"`
	MatchedAt           map[string]int64           `json:",omitempty"`
	WorkspaceSnapshot   json.RawMessage            `json:",omitempty"`
	Plans               map[string]automation.Task `json:",omitempty"`
	Semantic            string                     `json:",omitempty"`
	Excluded            bool                       `json:",omitempty"`
	DiscussRun          bool                       `json:",omitempty"`
	Background          bool
	NoStream            bool        `json:",omitempty"`
	SearchAsOf          int64       `json:",omitempty"`
	LastSearch          *searchPage `json:",omitempty"`
	PageHash            string      `json:",omitempty"`
	Remember            bool
	AdvancedPermissions bool
	Progress            agentharness.OmniProgress
	Sources             []Source
	Extra               []Source
	Calendars           []calendarCheck
	Materials           map[string]string
	History             bool
	Rounds              []ai.AgentResponse
	Reads               map[int]readRecord
	FreshProtocol       bool
	Prepared            bool
	Context             string
	Trace               string
	Denied              map[string]bool
	Elapsed             time.Duration
	Sensitive           bool
	SensitiveApproved   bool
	Private             bool
	FingerprintScope    string
	MemoryScope         string `json:",omitempty"`
	Fingerprint         string
	Traces              []agentharness.ToolTraceItem
}

type Runtime struct {
	Catalog        automation.Catalog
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
	return digest([]any{target(cfg), ai.AgentSharing(settings), settings.OmniRevision, settings.OmniMemory, settings.OmniAdvancedPermissions, settings.AiRequireConfirmEachTime, settings.AgentKnowledgeDir, r.History, r.Sources})
}

func Probe(sess *profilemgr.Session, s config.AppSettings) agentharness.EngineStatusDTO {
	cfg, err := ai.AgentProvider(sess, s)
	st := agentharness.EngineStatusDTO{ID: "omni", Name: "Omni AI", Builtin: true, Ready: err == nil, DefaultModel: s.AiModel, ProtocolLabel: s.AiProvider, Models: []agentharness.EngineModelOptionDTO{}}
	if err != nil {
		st.StatusSummary = err.Error()
		return st
	}
	st.Models = []agentharness.EngineModelOptionDTO{ModelOption(sess, cfg)}
	st.ToolMode = toolMode(sess.DB, target(cfg))
	st.StatusSummary = cfg.Model
	var usedCLI bool
	if sess.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_sessions WHERE engine<>'omni')`).Scan(&usedCLI) == nil {
		st.Preferred = !s.AgentEngineChosen && !usedCLI && s.AgentActiveEngine == "omni"
	}
	return st
}

func ModelOption(sess *profilemgr.Session, cfg ai.ProviderConfig) agentharness.EngineModelOptionDTO {
	efforts := ai.ModelEfforts(sess, cfg)
	return agentharness.EngineModelOptionDTO{ID: cfg.Model, Label: cfg.Model, Efforts: efforts.Levels, DefaultEffort: efforts.Default}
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
        progress_json=json_set(json_remove(progress_json,'$.omni.startedAt','$.omni.activeTool'),'$.omni.seq',r.seq+1)
        FROM omni_runs r WHERE agent_turns.id=r.id AND r.status='running'`); err != nil {
		return
	}
	if _, err = tx.Exec(`UPDATE omni_runs SET status='interrupted',seq=seq+1,
        checkpoint=json_set(json_remove(checkpoint,'$.Progress.startedAt','$.Progress.activeTool'),'$.Progress.seq',seq+1) WHERE status='running'`); err == nil {
		_ = tx.Commit()
	}
}
