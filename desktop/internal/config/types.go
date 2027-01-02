package config

const CurrentSettingsVersion = 1

type ProfileMeta struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Badge           string `json:"badge"`
	Color           string `json:"color"`
	CustomDir       string `json:"customDir,omitempty"`
	ThemePreference string `json:"themePreference"`
	PinEnabled      bool   `json:"pinEnabled"`
	PinSalt         string `json:"pinSalt,omitempty"`
	PinHash         string `json:"pinHash,omitempty"`
	CreatedAt       string `json:"createdAt"`
	LastActiveAt    string `json:"lastActiveAt"`
}

type ProfileRegistry struct {
	Version  int           `json:"version"`
	Profiles []ProfileMeta `json:"profiles"`
}

type AutoReplyConfig struct {
	Enabled                   bool   `json:"enabled"`
	AccountID                 string `json:"accountId"`
	StartTime                 string `json:"startTime"`
	EndTime                   string `json:"endTime"`
	ContactsAndSameDomainOnly bool   `json:"contactsAndSameDomainOnly"`
	LimitOncePer4Days         bool   `json:"limitOncePer4Days"`
	Subject                   string `json:"subject"`
	Body                      string `json:"body"`
	RepliedCount              int    `json:"repliedCount"`
	EnabledAtUnixMs           int64  `json:"enabledAtUnixMs,omitempty"`
}

type AppSettings struct {
	OtpSettings
	SettingsVersion            int    `json:"settingsVersion,omitempty"`
	ProxyMode                  string `json:"proxyMode"`
	ProxyProtocol              string `json:"proxyProtocol"`
	ProxyAddress               string `json:"proxyAddress"`
	Theme                      string `json:"theme"`
	ThemePreference            string `json:"themePreference"`
	Language                   string `json:"language"`
	Density                    string `json:"density"`
	MailListStyle              string `json:"mailListStyle,omitempty"`
	ComposeDisplayMode         string `json:"composeDisplayMode,omitempty"`
	SpamTrashPosition          string `json:"spamTrashPosition,omitempty"`
	ThreadOrder                string `json:"threadOrder,omitempty"`
	CornerRadius               string `json:"cornerRadius,omitempty"`
	FontSize                   string `json:"fontSize"`
	LaunchAtStartup            bool   `json:"launchAtStartup"`
	SilentStartToTray          bool   `json:"silentStartToTray"`
	CloseToTray                bool   `json:"closeToTray"`
	ShowDesktopNotifications   bool   `json:"showDesktopNotifications"`
	CalendarReminders          bool   `json:"calendarReminders"`
	CalendarCountdown          bool   `json:"calendarCountdown"`
	NotificationPermission     string `json:"notificationPermission"`
	SyncIntervalMinutes        int    `json:"syncIntervalMinutes"`
	OfflineRetentionDays       int    `json:"offlineRetentionDays"`
	ImapIdle                   bool   `json:"imapIdle"`
	DefaultSendAccountID       string `json:"defaultSendAccountId"`
	LockReplyToOriginalAccount bool   `json:"lockReplyToOriginalAccount"`
	UndoSendSeconds            int    `json:"undoSendSeconds"`
	DefaultFontFamily          string `json:"defaultFontFamily"`
	AutoAppendSignature        bool   `json:"autoAppendSignature"`
	AiEnabled                  bool   `json:"aiEnabled"`
	TranslationEnabled         bool   `json:"translationEnabled"`
	TranslationProvider        string `json:"translationProvider"`
	TranslationEndpoint        string `json:"translationEndpoint"`
	TranslationLibreEndpoint   string `json:"translationLibreEndpoint"`
	TranslationTimeoutSec      int    `json:"translationTimeoutSec"`
	AiAutoSummarizeOnOpen      bool   `json:"aiAutoSummarizeOnOpen"`
	AiRequireConfirmEachTime   bool   `json:"aiRequireConfirmEachTime"`
	AutomationRevision         uint64 `json:"automationRevision,omitempty"`
	OmniRevision               uint64 `json:"omniRevision,omitempty"`
	OmniMemory                 bool   `json:"omniMemory"`
	OmniAdvancedPermissions    bool   `json:"omniAdvancedPermissions"`
	AgentEngineChosen          bool   `json:"agentEngineChosen"`
	AiPersonalMemory           string `json:"aiPersonalMemory"`
	AiProvider                 string `json:"aiProvider"`
	AiModel                    string `json:"aiModel"`
	AiBaseURL                  string `json:"aiBaseUrl"`
	AiApiKeyMasked             string `json:"aiApiKeyMasked"`
	// 保留旧字段兼容已有工作空间配置；现在只控制是否发送邮件主题。
	AiIncludeSenderAndAttachments bool            `json:"aiIncludeSenderAndAttachments"`
	AiIncludeSenderName           bool            `json:"aiIncludeSenderName"`
	AiIncludeRecipientNames       bool            `json:"aiIncludeRecipientNames"`
	AiIncludeCcNames              bool            `json:"aiIncludeCcNames"`
	AiIncludeSentAt               bool            `json:"aiIncludeSentAt"`
	AiIncludePriority             bool            `json:"aiIncludePriority"`
	AiIncludeChatHistory          bool            `json:"aiIncludeChatHistory"`
	BlockRemoteImages             bool            `json:"blockRemoteImages"`
	PhishingCheckEnabled          bool            `json:"phishingCheckEnabled"`
	LocalEncryptionEnabled        bool            `json:"localEncryptionEnabled"`
	AutoReply                     AutoReplyConfig `json:"autoReply"`
	AttachmentCacheLimitGb        float64         `json:"attachmentCacheLimitGb"`
	McpEnabled                    bool            `json:"mcpEnabled"`
	McpPort                       int             `json:"mcpPort"`
	McpPaused                     bool            `json:"mcpPaused"`
	AgentActiveEngine             string          `json:"agentActiveEngine"`
	AgentDefaultCliEngine         string          `json:"agentDefaultCliEngine"`
	AgentCredentialMode           string          `json:"agentCredentialMode"`
	AgentKnowledgeDir             string          `json:"agentKnowledgeDir"`
	OmniAutoApprove               bool            `json:"omniAutoApprove"`
	AgentOmniModel                string          `json:"agentOmniModel"`
	AgentCodexModel               string          `json:"agentCodexModel"`
	AgentClaudeModel              string          `json:"agentClaudeModel"`
	AgentAgyModel                 string          `json:"agentAgyModel"`
	AgentCodebuddyModel           string          `json:"agentCodebuddyModel"`
	AgentCodebuddyAuthMode        string          `json:"agentCodebuddyAuthMode"`
	AgentCodebuddyEndpoint        string          `json:"agentCodebuddyEndpoint"`
	OAuthGoogleClientID           string          `json:"oauthGoogleClientId,omitempty"`
	OAuthOutlookClientID          string          `json:"oauthOutlookClientId,omitempty"`
}

type AppSettingsPatch struct {
	OtpSettingsPatch
	ProxyMode                     *string          `json:"proxyMode,omitempty"`
	ProxyProtocol                 *string          `json:"proxyProtocol,omitempty"`
	ProxyAddress                  *string          `json:"proxyAddress,omitempty"`
	Theme                         *string          `json:"theme,omitempty"`
	ThemePreference               *string          `json:"themePreference,omitempty"`
	Language                      *string          `json:"language,omitempty"`
	Density                       *string          `json:"density,omitempty"`
	MailListStyle                 *string          `json:"mailListStyle,omitempty"`
	ComposeDisplayMode            *string          `json:"composeDisplayMode,omitempty"`
	SpamTrashPosition             *string          `json:"spamTrashPosition,omitempty"`
	ThreadOrder                   *string          `json:"threadOrder,omitempty"`
	CornerRadius                  *string          `json:"cornerRadius,omitempty"`
	FontSize                      *string          `json:"fontSize,omitempty"`
	LaunchAtStartup               *bool            `json:"launchAtStartup,omitempty"`
	SilentStartToTray             *bool            `json:"silentStartToTray,omitempty"`
	CloseToTray                   *bool            `json:"closeToTray,omitempty"`
	ShowDesktopNotifications      *bool            `json:"showDesktopNotifications,omitempty"`
	CalendarReminders             *bool            `json:"calendarReminders,omitempty"`
	CalendarCountdown             *bool            `json:"calendarCountdown,omitempty"`
	NotificationPermission        *string          `json:"notificationPermission,omitempty"`
	SyncIntervalMinutes           *int             `json:"syncIntervalMinutes,omitempty"`
	OfflineRetentionDays          *int             `json:"offlineRetentionDays,omitempty"`
	ImapIdle                      *bool            `json:"imapIdle,omitempty"`
	DefaultSendAccountID          *string          `json:"defaultSendAccountId,omitempty"`
	LockReplyToOriginalAccount    *bool            `json:"lockReplyToOriginalAccount,omitempty"`
	UndoSendSeconds               *int             `json:"undoSendSeconds,omitempty"`
	DefaultFontFamily             *string          `json:"defaultFontFamily,omitempty"`
	AutoAppendSignature           *bool            `json:"autoAppendSignature,omitempty"`
	AiEnabled                     *bool            `json:"aiEnabled,omitempty"`
	TranslationEnabled            *bool            `json:"translationEnabled,omitempty"`
	TranslationProvider           *string          `json:"translationProvider,omitempty"`
	TranslationEndpoint           *string          `json:"translationEndpoint,omitempty"`
	TranslationLibreEndpoint      *string          `json:"translationLibreEndpoint,omitempty"`
	TranslationTimeoutSec         *int             `json:"translationTimeoutSec,omitempty"`
	AiAutoSummarizeOnOpen         *bool            `json:"aiAutoSummarizeOnOpen,omitempty"`
	AiRequireConfirmEachTime      *bool            `json:"aiRequireConfirmEachTime,omitempty"`
	OmniMemory                    *bool            `json:"omniMemory,omitempty"`
	OmniAdvancedPermissions       *bool            `json:"omniAdvancedPermissions,omitempty"`
	AiPersonalMemory              *string          `json:"aiPersonalMemory,omitempty"`
	AiProvider                    *string          `json:"aiProvider,omitempty"`
	AiModel                       *string          `json:"aiModel,omitempty"`
	AiBaseURL                     *string          `json:"aiBaseUrl,omitempty"`
	AiIncludeSenderAndAttachments *bool            `json:"aiIncludeSenderAndAttachments,omitempty"`
	AiIncludeSenderName           *bool            `json:"aiIncludeSenderName,omitempty"`
	AiIncludeRecipientNames       *bool            `json:"aiIncludeRecipientNames,omitempty"`
	AiIncludeCcNames              *bool            `json:"aiIncludeCcNames,omitempty"`
	AiIncludeSentAt               *bool            `json:"aiIncludeSentAt,omitempty"`
	AiIncludePriority             *bool            `json:"aiIncludePriority,omitempty"`
	AiIncludeChatHistory          *bool            `json:"aiIncludeChatHistory,omitempty"`
	BlockRemoteImages             *bool            `json:"blockRemoteImages,omitempty"`
	PhishingCheckEnabled          *bool            `json:"phishingCheckEnabled,omitempty"`
	LocalEncryptionEnabled        *bool            `json:"localEncryptionEnabled,omitempty"`
	AutoReply                     *AutoReplyConfig `json:"autoReply,omitempty"`
	AttachmentCacheLimitGb        *float64         `json:"attachmentCacheLimitGb,omitempty"`
	McpEnabled                    *bool            `json:"mcpEnabled,omitempty"`
	McpPort                       *int             `json:"mcpPort,omitempty"`
	McpPaused                     *bool            `json:"mcpPaused,omitempty"`
	AgentActiveEngine             *string          `json:"agentActiveEngine,omitempty"`
	AgentDefaultCliEngine         *string          `json:"agentDefaultCliEngine,omitempty"`
	AgentCredentialMode           *string          `json:"agentCredentialMode,omitempty"`
	AgentKnowledgeDir             *string          `json:"agentKnowledgeDir,omitempty"`
	OmniAutoApprove               *bool            `json:"omniAutoApprove,omitempty"`
	AgentOmniModel                *string          `json:"agentOmniModel,omitempty"`
	AgentCodexModel               *string          `json:"agentCodexModel,omitempty"`
	AgentClaudeModel              *string          `json:"agentClaudeModel,omitempty"`
	AgentAgyModel                 *string          `json:"agentAgyModel,omitempty"`
	AgentCodebuddyModel           *string          `json:"agentCodebuddyModel,omitempty"`
	AgentCodebuddyAuthMode        *string          `json:"agentCodebuddyAuthMode,omitempty"`
	AgentCodebuddyEndpoint        *string          `json:"agentCodebuddyEndpoint,omitempty"`
	OAuthGoogleClientID           *string          `json:"oauthGoogleClientId,omitempty"`
	OAuthOutlookClientID          *string          `json:"oauthOutlookClientId,omitempty"`
}
