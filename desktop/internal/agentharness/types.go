package agentharness

import (
	"context"
	"errors"
)

var (
	ErrMissingExecutable = errors.New("agent executable unavailable")
	ErrLoginRequired     = errors.New("agent login required")
	ErrProtocolFailed    = errors.New("agent protocol failed")
	ErrInterrupted       = errors.New("agent turn interrupted")
)

type EngineModelOptionDTO struct {
	Efforts       []string `json:"efforts,omitempty"`
	DefaultEffort string   `json:"defaultEffort,omitempty"`
	ID            string   `json:"id"`
	Label         string   `json:"label"`
	IsDefault     bool     `json:"isDefault,omitempty"`
}

type EngineStatusDTO struct {
	Builtin         bool                   `json:"builtin,omitempty"`
	Ready           bool                   `json:"ready,omitempty"`
	ToolMode        string                 `json:"toolMode,omitempty"`
	Preferred       bool                   `json:"preferred,omitempty"`
	ID              string                 `json:"id"`            // "codex" | "codebuddy" | "claude" | "agy"
	Name            string                 `json:"name"`          // "OpenAI Codex CLI" | ...
	ProtocolLabel   string                 `json:"protocolLabel"` // "codex app-server" | "stream-json" | "agy acp"
	Installed       bool                   `json:"installed"`
	CanAutoInstall  bool                   `json:"canAutoInstall,omitempty"`
	DesktopDetected bool                   `json:"desktopDetected,omitempty"`
	ExecutablePath  string                 `json:"executablePath,omitempty"`
	Version         string                 `json:"version,omitempty"`
	Authenticated   bool                   `json:"authenticated"`
	AuthMode        string                 `json:"authMode,omitempty"`
	CredentialMode  string                 `json:"credentialMode"` // "reuse_local" | "isolated"
	StatusSummary   string                 `json:"statusSummary"`
	ErrorMessage    string                 `json:"errorMessage,omitempty"`
	DefaultModel    string                 `json:"defaultModel,omitempty"`
	Models          []EngineModelOptionDTO `json:"models"`
}

type LoginHandle interface {
	ID() string
	Wait() error
	Cancel()
}

type ToolTraceItem struct {
	CallID     string `json:"callId,omitempty"`
	ToolName   string `json:"toolName"`
	Summary    string `json:"summary"`
	Status     string `json:"status"`
	DurationMs int64  `json:"durationMs"`
	DraftID    string `json:"draftId,omitempty"`
	ApprovalID string `json:"approvalId,omitempty"`
}

type EventSink interface {
	OnReasoningDelta(delta string)
	OnTextDelta(delta string)
	OnToolTrace(trace ToolTraceItem)
}

type PermissionDecision string

const (
	PermissionAllowOnce    PermissionDecision = "allow_once"
	PermissionAllowSession PermissionDecision = "allow_session"
	PermissionDeny         PermissionDecision = "deny"
)

type ToolPermissionRequest struct {
	ToolName   string
	Summary    string
	Detail     string
	RiskLevel  string // "normal" | "elevated"
	PerCommand bool
}

type ImageAttachment struct {
	Name     string
	MimeType string
	Data     []byte
}

type PermissionPrompter interface {
	RequestToolPermission(ctx context.Context, req ToolPermissionRequest) PermissionDecision
}

type TurnRequest struct {
	Effort              string
	OnProgress          func(CodexProgress)
	OnCatalogReady      func(func(context.Context) ([]McpServerInfo, error))
	OnSteerReady        func(func(context.Context, string) error)
	SessionID           string
	TurnID              string
	RemoteSessionID     string
	Model               string
	Prompt              string
	Images              []ImageAttachment
	SkillID             string
	SkillPrompt         string
	CredentialMode      string
	ProfileDir          string
	KnowledgeDir        string
	McpEndpointURL      string
	McpBearerToken      string
	AdvancedPermissions bool
}

type TurnOutcome struct {
	Content         string          `json:"content"`
	Reasoning       string          `json:"reasoning"`
	RemoteSessionID string          `json:"remoteSessionId"`
	ToolTraces      []ToolTraceItem `json:"toolTraces"`
	Interrupted     bool            `json:"interrupted"`
}

type Driver interface {
	ID() string // "codex" | "claude" | "agy"
	Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error)
	StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error)
	RunTurn(ctx context.Context, req TurnRequest, sink EventSink) (TurnOutcome, error)
}
