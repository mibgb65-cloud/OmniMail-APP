package events

const (
	AgentTurnDelta   = "omnimail:agent:turn-delta"
	AgentToolTrace   = "omnimail:agent:tool-trace"
	AgentUINavigate  = "omnimail:agent:ui-navigate"
	AgentUIHighlight = "omnimail:agent:ui-highlight"
	AgentLoginURL    = "omnimail:agent:login-url"
	CalendarUpdated  = CalendarChanged
)

type AgentTurnDeltaPayload struct {
	ProfileID       string `json:"profileId"`
	SessionID       string `json:"sessionId"`
	TurnID          string `json:"turnId"`
	Engine          string `json:"engine"`
	Status          string `json:"status"` // "running" | "completed" | "interrupted" | "failed"
	ContentDelta    string `json:"contentDelta,omitempty"`
	ReasoningDelta  string `json:"reasoningDelta,omitempty"`
	RemoteSessionID string `json:"remoteSessionId,omitempty"`
	ErrorMessage    string `json:"errorMessage,omitempty"`
	DurationMs      int64  `json:"durationMs,omitempty"`
}

type AgentToolTracePayload struct {
	ProfileID  string `json:"profileId"`
	SessionID  string `json:"sessionId,omitempty"`
	TurnID     string `json:"turnId,omitempty"`
	Engine     string `json:"engine"`
	ToolName   string `json:"toolName"`
	Summary    string `json:"summary"`
	Status     string `json:"status"` // "running" | "allowed" | "redacted" | "pending_approval" | "blocked_sensitive" | "denied" | "error"
	DurationMs int64  `json:"durationMs"`
	DraftID    string `json:"draftId,omitempty"`
	ApprovalID string `json:"approvalId,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	CreatedAt  int64  `json:"createdAt"`
}

type AgentUINavigatePayload struct {
	ProfileID    string `json:"profileId"`
	Engine       string `json:"engine"`
	Route        string `json:"route"` // "mail" | "chat" | "calendar" | "contacts"
	Folder       string `json:"folder,omitempty"`
	MailID       string `json:"mailId,omitempty"`
	PeerEmail    string `json:"peerEmail,omitempty"`
	CalendarDate string `json:"calendarDate,omitempty"`
	CalendarView string `json:"calendarView,omitempty"` // "month" | "week" | "agenda"
	SearchQuery  string `json:"searchQuery,omitempty"`
}

type AgentUIHighlightPayload struct {
	ProfileID string   `json:"profileId"`
	Engine    string   `json:"engine"`
	MailIDs   []string `json:"mailIds"`
	Reason    string   `json:"reason"`
}

type AgentLoginURLPayload struct {
	ProfileID string `json:"profileId"`
	Engine    string `json:"engine"`
	AuthURL   string `json:"authUrl"`
}
