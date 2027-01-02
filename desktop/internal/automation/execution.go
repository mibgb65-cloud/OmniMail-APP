package automation

import (
	"database/sql"
	"encoding/json"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai/modelinfo"
	"omnimail/internal/config"
)

type Options struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Effort   string `json:"effort,omitempty"`
	Access   string `json:"access,omitempty"`
}

func (t *Task) validateExecution() error {
	if t.Engine == "" {
		t.Engine = "codex"
	}
	if !config.IsValidAgentEngine(t.Engine) || strings.TrimSpace(t.Engine) != t.Engine {
		return invalid("请选择可用的智能体")
	}
	if t.Archived && t.Enabled {
		return invalid("请先恢复已归档的任务")
	}
	if t.Options == nil {
		return nil
	}
	if !t.UsesAgent() {
		t.Options = nil
		return nil
	}
	o := t.Options
	model, err := config.ValidateAgentModelID(o.Model)
	if err != nil || model != o.Model || !oneOf(o.Access, "", "read", "write") {
		return invalid("请核对自动化模型和授权范围")
	}
	if o.Provider != "" && (t.Engine != "omni" || len(o.Provider) > 32 || strings.ContainsAny(o.Provider, " /\\\t\r\n")) {
		return invalid("请核对模型服务商")
	}
	if o.Effort != "" && !(t.Engine == "codex" && agentharness.ValidEffort(o.Effort) || t.Engine == "omni" && modelinfo.ValidID(o.Effort)) {
		return invalid("不支持该思考强度")
	}
	return nil
}

func storeExecution(tx *sql.Tx, t Task, changed bool) error {
	revision := 0
	if changed {
		revision = t.Revision + 1
	}
	raw, err := json.Marshal(t.Options)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO automation_execution(task_id,engine,options,archived,origin,operation,source,config_revision) VALUES(?,?,?,?,?,?,?,?)
 ON CONFLICT(task_id) DO UPDATE SET engine=excluded.engine,options=excluded.options,archived=excluded.archived,origin=excluded.origin,operation=excluded.operation,source=excluded.source,
 config_revision=CASE WHEN ? THEN excluded.config_revision ELSE config_revision END`, t.ID, t.Engine, string(raw), t.Archived, t.OriginTurn, t.Operation, t.RunID, revision, changed)
	return err
}

const executionSelect = `,coalesce((SELECT json_object('engine',engine,'options',json(options),'archived',json(CASE archived WHEN 1 THEN 'true' ELSE 'false' END),'originTurn',origin,'operation',operation,'runId',source) FROM automation_execution WHERE task_id=agent_automations.id),'')`
