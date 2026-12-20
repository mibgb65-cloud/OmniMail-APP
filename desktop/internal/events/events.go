package events

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/otp"
)

const (
	ProfileSwitched      = "omnimail:profile:switched"
	AccountOAuthProgress = "omnimail:account:oauth-progress"
	AccountOAuthResult   = "omnimail:account:oauth-result"
	AccountStatus        = "omnimail:account:status"
	SyncProgress         = "omnimail:sync:progress"
	MailDelta            = "omnimail:mail:delta"
	ReplyReminder        = "omnimail:mail:reply-reminder"
	MailImportProgress   = "omnimail:mail:import-progress"
	CalendarChanged      = "omnimail:calendar:changed"
	MailOtpDetected      = "omnimail:mail:otp-detected"
	OutboxUpdated        = "omnimail:outbox:updated"
	AttachmentProgress   = "omnimail:attachment:progress"
	AiChunk              = "omnimail:ai:chunk"
	AiDone               = "omnimail:ai:done"
	AiError              = "omnimail:ai:error"
	DesktopIntent        = "omnimail:desktop:intent"
	UpdaterProgress      = "updater:progress"
	McpStatusChanged     = "omnimail:mcp:status-changed"
	McpApprovalUpdated   = "omnimail:mcp:approval-updated"
	McpAuditAppended     = "omnimail:mcp:audit-appended"
	McpOpenDraft         = "omnimail:mcp:open-draft"
)

type CalendarChangedPayload struct {
	ProfileID string `json:"profileId"`
	AccountID string `json:"accountId"`
	MessageID string `json:"messageId"`
}

type ProfileSwitchedPayload struct {
	ProfileID       string `json:"profileId"`
	ProfileName     string `json:"profileName"`
	ThemePreference string `json:"themePreference"`
}

type AccountOAuthProgressPayload struct {
	FlowID      string `json:"flowId"`
	Provider    string `json:"provider,omitempty"`
	Phase       string `json:"phase"` // "exchanging" | "verifying"
	Email       string `json:"email,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

type AccountOAuthResultPayload struct {
	FlowID       string `json:"flowId"`
	Provider     string `json:"provider,omitempty"`
	OK           bool   `json:"ok"`
	Email        string `json:"email,omitempty"`
	DisplayName  string `json:"displayName,omitempty"`
	FailurePhase string `json:"failurePhase,omitempty"` // "config" | "browser_auth" | "probe" | "vault"
	ActionKind   string `json:"actionKind,omitempty"`   // "" | "configure_client_id" | "outlook_enable_imap" | "outlook_confirm_mailbox" | "outlook_manage_alias" | "gmail_enable_imap"
	Report       any    `json:"report,omitempty"`       // *mailproto.ConnectionTestReport
	Account      any    `json:"account,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

type AccountStatusPayload struct {
	AccountID    string `json:"accountId"`
	Status       string `json:"status"`
	LastError    string `json:"lastError"`
	LastSyncedAt int64  `json:"lastSyncedAt"`
	PushState    string `json:"pushState,omitempty"`
	LastPushAt   int64  `json:"lastPushAt,omitempty"`
}

type SyncProgressPayload struct {
	AccountID string `json:"accountId"`
	Status    string `json:"status"`
	Stage     string `json:"stage"`
	Mailbox   string `json:"mailbox,omitempty"`
	Current   int    `json:"current"`
	Total     int    `json:"total"`
	StartedAt int64  `json:"startedAt,omitempty"`
}

type MailDeltaPayload struct {
	AccountID      string         `json:"accountId"`
	AddedIDs       []string       `json:"addedIds,omitempty"`
	UpdatedIDs     []string       `json:"updatedIds,omitempty"`
	RemovedIDs     []string       `json:"removedIds,omitempty"`
	HistoryFolders []string       `json:"historyFolders,omitempty"`
	FolderCounts   map[string]int `json:"folderCounts,omitempty"`
}

type MailOtpDetectedPayload struct {
	OpenMailIntent
	AccountTag  string         `json:"accountTag"`
	Sender      string         `json:"sender"`
	Subject     string         `json:"subject"`
	Otp         otp.MailOtpDTO `json:"otp"`
	AutoCopied  bool           `json:"autoCopied"`
	ShowInToast bool           `json:"showInToast"`
}

type OutboxUpdatedPayload struct {
	JobID       string `json:"jobId"`
	State       string `json:"state"`
	NotBeforeAt int64  `json:"notBeforeAt"`
	LastError   string `json:"lastError,omitempty"`
}

type AttachmentProgressPayload struct {
	AttachmentID    string `json:"attachmentId"`
	Status          string `json:"status"`
	Progress        int    `json:"progress"`
	DownloadedBytes int64  `json:"downloadedBytes"`
	TotalBytes      int64  `json:"totalBytes"`
}

type AiChunkPayload struct {
	RequestID string `json:"requestId"`
	MailID    string `json:"mailId,omitempty"`
	Delta     string `json:"delta"`
}

type AiDonePayload struct {
	RequestID string `json:"requestId"`
	MailID    string `json:"mailId,omitempty"`
	FullText  string `json:"fullText"`
	Tokens    int    `json:"tokens,omitempty"`
}

type AiErrorPayload struct {
	RequestID string `json:"requestId"`
	MailID    string `json:"mailId,omitempty"`
	RunStatus string `json:"runStatus"`
	Message   string `json:"message"`
}

type DesktopIntentPayload struct {
	Type     string          `json:"type"`
	Payload  string          `json:"payload,omitempty"`
	OpenMail *OpenMailIntent `json:"openMail,omitempty"`
}

// Bus 封装 Wails v3 事件推送，并在单测无窗口环境下支持本地监听器断言。
type Bus struct {
	mu        sync.RWMutex
	window    *application.WebviewWindow
	listeners []func(name string, payload any)
}

func NewBus() *Bus {
	return &Bus{}
}

// 业务事件仅交给工作台。辅助窗口按需接收独立的展示数据。
func (b *Bus) BindWindow(window *application.WebviewWindow) {
	b.mu.Lock()
	b.window = window
	b.mu.Unlock()
}

func (b *Bus) Subscribe(fn func(name string, payload any)) {
	b.mu.Lock()
	b.listeners = append(b.listeners, fn)
	b.mu.Unlock()
}

func (b *Bus) Emit(name string, payload any) {
	if b == nil {
		return
	}
	b.mu.RLock()
	window := b.window
	subs := make([]func(string, any), len(b.listeners))
	copy(subs, b.listeners)
	b.mu.RUnlock()

	if window != nil {
		window.DispatchWailsEvent(&application.CustomEvent{Name: name, Data: payload})
	}
	for _, fn := range subs {
		fn(name, payload)
	}
}
