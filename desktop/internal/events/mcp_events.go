package events

type McpStatusChangedPayload struct {
	Enabled      bool   `json:"enabled"`
	Paused       bool   `json:"paused"`
	Running      bool   `json:"running"`
	Port         int    `json:"port"`
	EndpointURL  string `json:"endpointUrl"`
	LastError    string `json:"lastError,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
	PendingCount int    `json:"pendingCount"`
}

type McpApprovalUpdatedPayload struct {
	ApprovalID string `json:"approvalId"`
	DraftID    string `json:"draftId,omitempty"`
	State      string `json:"state"`
	OutboxJob  string `json:"outboxJobId,omitempty"`
}

type McpAuditAppendedPayload struct {
	ID            string `json:"id"`
	ClientName    string `json:"clientName"`
	ToolName      string `json:"toolName"`
	TargetSummary string `json:"targetSummary"`
	Status        string `json:"status"`
	ErrorCode     string `json:"errorCode,omitempty"`
	ApprovalID    string `json:"approvalId,omitempty"`
	CreatedAt     int64  `json:"createdAt"`
}

type McpOpenDraftPayload struct {
	DraftID string `json:"draftId"`
}
