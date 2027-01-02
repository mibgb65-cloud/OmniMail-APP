package mcpserver

const (
	ScopeRunAutomation     = "run_automation"
	ScopeProposeAutomation = "propose_automation"
	ScopeReadMeta          = "read_meta"
	ScopeReadAttachments   = "read_attachments"
	ScopeReadKnowledge     = "read_knowledge"
	ScopeReadBusiness      = "read_business"
	ScopeReadBody          = "read_body"
	ScopeWriteDraft        = "write_draft"
	ScopeSendMail          = "send_mail"
	ScopeReadContacts      = "read_contacts"
	ScopeReadFolders       = "read_folders"
	ScopeUIControl         = "ui_control"
	ScopeReadCalendar      = "read_calendar"
	ScopeWriteCalendar     = "write_calendar"
	ScopeManageMail        = "manage_mail"
	ScopeManageSettings    = "manage_settings"

	TransportMCP = "mcp"
	TransportAPI = "api"

	SendPolicyDisabled         = "disabled"
	SendPolicyApproval         = "approval"
	SendPolicyDirectControlled = "direct_controlled"

	ApprovalPending         = "pending_approval"
	ApprovalApproved        = "approved"
	ApprovalOpenedInCompose = "opened_in_compose"
	ApprovalRejected        = "rejected"
	ApprovalExpired         = "expired"

	AuditAllowed          = "allowed"
	AuditRedacted         = "redacted"
	AuditPendingApproval  = "pending_approval"
	AuditBlockedSensitive = "blocked_sensitive"
	AuditDenied           = "denied"
	AuditError            = "error"
)

type ServerStatusDTO struct {
	Enabled             bool   `json:"enabled"`
	Paused              bool   `json:"paused"`
	Running             bool   `json:"running"`
	Port                int    `json:"port"`
	EndpointURL         string `json:"endpointUrl"`
	ActiveProfileID     string `json:"activeProfileId"`
	ActiveProfileName   string `json:"activeProfileName"`
	ProfileLocked       bool   `json:"profileLocked"`
	ActiveClientCount   int    `json:"activeClientCount"`
	TodayCallCount      int    `json:"todayCallCount"`
	PendingApprovalCnt  int    `json:"pendingApprovalCount"`
	HardBlockedTodayCnt int    `json:"hardBlockedTodayCount"`
	GuardedTodayCnt     int    `json:"guardedTodayCount"`
	LastError           string `json:"lastError,omitempty"`
	ErrorCode           string `json:"errorCode,omitempty"`
}

type ClientKeyDTO struct {
	automated         bool
	taskAccess        string
	internalAgent     bool
	LocalConnection   bool     `json:"localConnection,omitempty"`
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	DetectedClient    string   `json:"detectedClient,omitempty"`
	Preset            string   `json:"preset"`
	TokenPrefix       string   `json:"tokenPrefix"`
	Scopes            []string `json:"scopes"`
	AllowedAccountIDs []string `json:"allowedAccountIds"`
	AllAccounts       bool     `json:"allAccounts"`
	Transport         string   `json:"transport"`
	SendPolicy        string   `json:"sendPolicy"`
	HourlySendLimit   int      `json:"hourlySendLimit"`
	AllowOTPPlaintext bool     `json:"allowOtpPlaintext"`
	RevokedAt         int64    `json:"revokedAt,omitempty"`
	LastUsedAt        int64    `json:"lastUsedAt,omitempty"`
	CreatedAt         int64    `json:"createdAt"`
	UpdatedAt         int64    `json:"updatedAt"`
}

type CreateClientKeyRequest struct {
	Name              string   `json:"name"`
	Preset            string   `json:"preset"`
	Scopes            []string `json:"scopes"`
	AllowedAccountIDs []string `json:"allowedAccountIds"`
	AllAccounts       bool     `json:"allAccounts"`
	Transport         string   `json:"transport"`
	SendPolicy        string   `json:"sendPolicy"`
	HourlySendLimit   int      `json:"hourlySendLimit"`
	AllowOTPPlaintext bool     `json:"allowOtpPlaintext"`
}

type CreateClientKeyResponse struct {
	Client      ClientKeyDTO `json:"client"`
	PlainToken  string       `json:"plainToken"`
	EndpointURL string       `json:"endpointUrl"`
}

type UpdateClientKeyRequest struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Preset            string   `json:"preset"`
	Scopes            []string `json:"scopes"`
	AllowedAccountIDs []string `json:"allowedAccountIds"`
	AllAccounts       bool     `json:"allAccounts"`
	SendPolicy        string   `json:"sendPolicy"`
	HourlySendLimit   int      `json:"hourlySendLimit"`
	AllowOTPPlaintext bool     `json:"allowOtpPlaintext"`
}

type SendApprovalDTO struct {
	ID            string   `json:"id"`
	ClientID      string   `json:"clientId"`
	ClientName    string   `json:"clientName"`
	ClientPreset  string   `json:"clientPreset"`
	DraftID       string   `json:"draftId"`
	AccountID     string   `json:"accountId"`
	FromEmail     string   `json:"fromEmail"`
	ProviderLabel string   `json:"providerLabel"`
	To            []string `json:"to"`
	Cc            []string `json:"cc"`
	Bcc           []string `json:"bcc"`
	Subject       string   `json:"subject"`
	BodyPreview   string   `json:"bodyPreview"`
	State         string   `json:"state"`
	OutboxJobID   string   `json:"outboxJobId,omitempty"`
	CreatedAt     int64    `json:"createdAt"`
	ExpiresAt     int64    `json:"expiresAt"`
	ResolvedAt    int64    `json:"resolvedAt,omitempty"`
}

type AuditLogDTO struct {
	InternalAgent bool   `json:"internalAgent"`
	ID            string `json:"id"`
	ClientID      string `json:"clientId"`
	ClientName    string `json:"clientName"`
	ToolName      string `json:"toolName"`
	TargetSummary string `json:"targetSummary"`
	Status        string `json:"status"`
	ErrorCode     string `json:"errorCode,omitempty"`
	DraftID       string `json:"draftId,omitempty"`
	ApprovalID    string `json:"approvalId,omitempty"`
	CreatedAt     int64  `json:"createdAt"`
}

type AuditFilter struct {
	Category string `json:"category"` // "all" | "pending_approval" | "blocked"
	Limit    int    `json:"limit"`
}

type WorkspaceContextDTO struct {
	TaskAccess           string               `json:"-"`
	Automated            bool                 `json:"-"`
	References           []WorkspaceReference `json:"references,omitempty"`
	ProfileID            string               `json:"profileId,omitempty"`
	Screen               string               `json:"screen"`
	ActiveFolder         string               `json:"activeFolder,omitempty"`
	SelectedMailID       string               `json:"selectedMailId,omitempty"`
	SelectedPeerEmail    string               `json:"selectedPeerEmail,omitempty"`
	SelectedCalendarDate string               `json:"selectedCalendarDate,omitempty"`
}
