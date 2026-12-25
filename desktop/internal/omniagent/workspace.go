package omniagent

import (
	"context"
	"database/sql"
	"encoding/json"
	jsonv2 "encoding/json/v2"

	"github.com/cloudwego/eino/schema"
	einoschema "github.com/eino-contrib/jsonschema"
	"github.com/google/jsonschema-go/jsonschema"

	"omnimail/internal/profilemgr"
)

// Workspace 由桌面工作空间提供。执行前重新核对活动会话、具体工具和审批对应的对象版本。
type Workspace interface {
	OmniTools() []WorkspaceTool
	PrepareOmniTool(context.Context, *profilemgr.Session, WorkspaceCall) (WorkspaceOperation, error)
}

type WorkspaceTool struct {
	Name, Description string
	InputSchema       map[string]any
	ReadOnly          bool
}

type WorkspaceCall struct {
	CheckSend      func(context.Context, *sql.Tx) error
	Reference      func(kind, value string) string
	ShareText      func(string) string
	ReadOnly       bool
	Name           string
	Args, Snapshot json.RawMessage
}

type WorkspaceOperation struct {
	Detail  string
	Version string
	Execute func(context.Context) (WorkspaceResult, error)
}

// Text 是已按共享设置逐字段脱敏、可发送给模型的完整 JSON。
type WorkspaceResult struct {
	File          *WorkspaceFile
	DraftVersions map[string]string
	ReadMailIDs   []string
	Text          string
	Sources       []Source
}

type workspaceTool struct {
	name     string
	info     *schema.ToolInfo
	input    *jsonschema.Resolved
	readOnly bool
}

func (d workspaceTool) validate(raw json.RawMessage) error {
	var args map[string]any
	if jsonv2.Unmarshal(raw, &args) != nil || args == nil || d.input.Validate(args) != nil {
		return errArguments
	}
	return nil
}

// 复用工作空间声明作为模型参数和本地校验的唯一来源。已有带资料编号的工具保留其协议。
func (e *execution) registerWorkspace() error {
	r := e.run
	r.workspaceTools = nil
	if e.Workspace == nil || r.Background || r.Skill != "" {
		return nil
	}
	r.workspaceTools = map[string]workspaceTool{}
	for _, spec := range e.Workspace.OmniTools() {
		name := spec.Name
		switch name {
		case "read_automations", "configure_automation":
			continue
		case "search_messages":
			name = "search_mailbox"
		case "get_thread":
			name = "read_thread"
		}
		raw, err := json.Marshal(spec.InputSchema)
		if err != nil {
			return err
		}
		var params einoschema.Schema
		var check jsonschema.Schema
		if json.Unmarshal(raw, &params) != nil || json.Unmarshal(raw, &check) != nil {
			return errArguments
		}
		input, err := check.Resolve(nil)
		if err != nil {
			return err
		}
		info := &schema.ToolInfo{Name: name, Desc: spec.Description, ParamsOneOf: schema.NewParamsOneOfByJSONSchema(&params)}
		r.workspaceTools[name] = workspaceTool{name: spec.Name, info: info, input: input, readOnly: spec.ReadOnly}
	}
	return nil
}
