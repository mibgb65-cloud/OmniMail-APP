package agentharness

// 公开快照只含界面需要的进度，模型协议内容和凭据留在后端。
type OmniProposal struct {
	Operation  string   `json:"operation,omitempty"`
	Event      string   `json:"event,omitempty"`
	Editing    bool     `json:"editing,omitempty"`
	Operations []string `json:"operations,omitempty"`
	Cadence    string   `json:"cadence,omitempty"`
	Weekday    int      `json:"weekday,omitempty"`
	MonthDay   int      `json:"monthDay,omitempty"`
	Interval   int      `json:"interval,omitempty"`

	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Ref   string `json:"ref"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Start string `json:"start"`
	End   string `json:"end"`
	Saved string `json:"saved,omitempty"`
}

type OmniProgress struct {
	Effort       string          `json:"effort,omitempty"`
	ActiveTool   string          `json:"activeTool,omitempty"`
	StartedAt    int64           `json:"startedAt,omitempty"`
	PausedBy     string          `json:"pausedBy,omitempty"`
	Proposals    []OmniProposal  `json:"proposals,omitempty"`
	Seq          int             `json:"seq"`
	StreamSeq    int             `json:"streamSeq,omitempty"`
	Calls        int             `json:"calls"`
	Tools        int             `json:"tools"`
	Tokens       int             `json:"tokens,omitempty"`
	Waiting      *OmniDecision   `json:"waiting,omitempty"`
	Sources      []OmniSource    `json:"sources,omitempty"`
	Replies      []OmniReply     `json:"replies,omitempty"`
	Trace        []ToolTraceItem `json:"trace,omitempty"`
	LocalOnly    bool            `json:"localOnly,omitempty"`
	Partial      bool            `json:"partial,omitempty"`
	MemoryCount  int             `json:"memoryCount,omitempty"`
	Summary      string          `json:"summary,omitempty"`
	Notes        []string        `json:"notes,omitempty"`
	Recall       []string        `json:"recall,omitempty"`
	ApprovalMode string          `json:"approvalMode,omitempty"`
	Mode         string          `json:"mode"`
}

type OmniSource struct {
	Read      bool   `json:"read,omitempty"`
	Ref       string `json:"ref"`
	Kind      string `json:"kind"`
	ID        string `json:"id"`
	AccountID string `json:"accountId,omitempty"`
	Label     string `json:"label"`
}

type OmniReply struct {
	Ref        string `json:"ref"`
	Body       string `json:"body"`
	MailID     string `json:"mailId"`
	DraftID    string `json:"draftId,omitempty"`
	ApprovalID string `json:"approvalId,omitempty"`
	State      string `json:"state,omitempty"`
}

type OmniDecision struct {
	Kind      string `json:"kind"`
	Detail    string `json:"detail"`
	ExpiresAt int64  `json:"expiresAt"`
}
