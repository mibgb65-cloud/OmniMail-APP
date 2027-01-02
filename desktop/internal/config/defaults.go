package config

import "time"

func DefaultAppSettings() AppSettings {
	return AppSettings{
		SettingsVersion:               CurrentSettingsVersion,
		ProxyMode:                     ProxyModeSystem,
		ProxyProtocol:                 ProxyProtoHTTP,
		OtpSettings:                   OtpSettings{OtpEngine: OtpEngineClairic, OtpShowCodeInSystemToast: true, OtpMarkReadOnCopy: true},
		Theme:                         "light",
		ThemePreference:               "system",
		Language:                      "zh-CN",
		Density:                       "comfortable",
		MailListStyle:                 MailListStyleCard,
		ComposeDisplayMode:            ComposeDisplayPane,
		SpamTrashPosition:             SpamTrashAfterArchive,
		ThreadOrder:                   ThreadNewestFirst,
		CornerRadius:                  CornerRadiusMedium,
		FontSize:                      "standard",
		LaunchAtStartup:               false,
		SilentStartToTray:             false,
		CloseToTray:                   true,
		ShowDesktopNotifications:      true,
		CalendarCountdown:             true,
		NotificationPermission:        "granted",
		SyncIntervalMinutes:           5,
		OfflineRetentionDays:          90,
		ImapIdle:                      true,
		DefaultSendAccountID:          "",
		LockReplyToOriginalAccount:    true,
		UndoSendSeconds:               10,
		DefaultFontFamily:             "Inter / Noto Sans SC",
		AutoAppendSignature:           true,
		AiEnabled:                     false,
		TranslationEnabled:            true,
		TranslationProvider:           TranslationProviderFree,
		TranslationEndpoint:           DefaultTranslationEndpoint,
		TranslationLibreEndpoint:      DefaultLibreEndpoint,
		TranslationTimeoutSec:         DefaultTranslationTimeoutSec,
		AiAutoSummarizeOnOpen:         false,
		AiRequireConfirmEachTime:      true,
		AiProvider:                    "openai",
		AiModel:                       "gpt-4.1-mini",
		AiBaseURL:                     "https://api.openai.com/v1",
		AiIncludeSenderAndAttachments: false,
		OmniMemory:                    true,
		OmniAdvancedPermissions:       true,
		AiIncludeChatHistory:          true,
		BlockRemoteImages:             true,
		PhishingCheckEnabled:          true,
		LocalEncryptionEnabled:        true,
		AutoReply:                     defaultAutoReply(time.Now()),
		AttachmentCacheLimitGb:        2.0,
		McpEnabled:                    false,
		McpPort:                       DefaultMcpPort,
		McpPaused:                     false,
		AgentActiveEngine:             AgentEngineOmni,
		AgentDefaultCliEngine:         AgentEngineCodex,
		AgentCredentialMode:           AgentCredentialReuseLocal,
		AgentKnowledgeDir:             "",
		AgentCodebuddyAuthMode:        CodebuddyAuthInternal,
	}
}

func ApplySettingsPatch(cur AppSettings, p AppSettingsPatch) AppSettings {
	out := cur
	out.OtpSettings.apply(p.OtpSettingsPatch)
	if p.Theme != nil && (*p.Theme == "light" || *p.Theme == "dark") {
		out.Theme = *p.Theme
	}
	if p.ThemePreference != nil && (*p.ThemePreference == "light" || *p.ThemePreference == "dark" || *p.ThemePreference == "system") {
		out.ThemePreference = *p.ThemePreference
	}
	if p.Language != nil && (*p.Language == "zh-CN" || *p.Language == "en-US") {
		out.Language = *p.Language
	}
	if p.Density != nil && (*p.Density == "comfortable" || *p.Density == "compact") {
		out.Density = *p.Density
	}
	applyAppearancePatch(&out, p)
	if p.FontSize != nil && (*p.FontSize == "small" || *p.FontSize == "standard" || *p.FontSize == "large") {
		out.FontSize = *p.FontSize
	}
	if p.LaunchAtStartup != nil {
		out.LaunchAtStartup = *p.LaunchAtStartup
	}
	if p.SilentStartToTray != nil {
		out.SilentStartToTray = *p.SilentStartToTray
	}
	if p.CloseToTray != nil {
		out.CloseToTray = *p.CloseToTray
	}
	if p.ShowDesktopNotifications != nil {
		out.ShowDesktopNotifications = *p.ShowDesktopNotifications
	}
	if p.CalendarReminders != nil {
		out.CalendarReminders = *p.CalendarReminders
	}
	if p.CalendarCountdown != nil {
		out.CalendarCountdown = *p.CalendarCountdown
	}
	if p.NotificationPermission != nil {
		out.NotificationPermission = *p.NotificationPermission
	}
	if p.SyncIntervalMinutes != nil && *p.SyncIntervalMinutes >= 1 && *p.SyncIntervalMinutes <= 120 {
		out.SyncIntervalMinutes = *p.SyncIntervalMinutes
	}
	if p.OfflineRetentionDays != nil && IsValidOfflineRetentionDays(*p.OfflineRetentionDays) {
		out.OfflineRetentionDays = *p.OfflineRetentionDays
	}
	if p.ImapIdle != nil {
		out.ImapIdle = *p.ImapIdle
	}
	if p.DefaultSendAccountID != nil {
		out.DefaultSendAccountID = *p.DefaultSendAccountID
	}
	if p.LockReplyToOriginalAccount != nil {
		out.LockReplyToOriginalAccount = *p.LockReplyToOriginalAccount
	}
	if p.UndoSendSeconds != nil && (*p.UndoSendSeconds == 5 || *p.UndoSendSeconds == 10 || *p.UndoSendSeconds == 20) {
		out.UndoSendSeconds = *p.UndoSendSeconds
	}
	if p.DefaultFontFamily != nil {
		out.DefaultFontFamily = *p.DefaultFontFamily
	}
	if p.AutoAppendSignature != nil {
		out.AutoAppendSignature = *p.AutoAppendSignature
	}
	if p.AiEnabled != nil {
		out.AiEnabled = *p.AiEnabled
	}
	applyTranslationPatch(&out, p)
	if p.AiAutoSummarizeOnOpen != nil {
		out.AiAutoSummarizeOnOpen = *p.AiAutoSummarizeOnOpen
	}
	if p.AiRequireConfirmEachTime != nil {
		out.AiRequireConfirmEachTime = *p.AiRequireConfirmEachTime
	}
	if p.AiProvider != nil {
		out.AiProvider = *p.AiProvider
	}
	if p.AiModel != nil {
		out.AiModel = *p.AiModel
	}
	if p.AiBaseURL != nil {
		out.AiBaseURL = *p.AiBaseURL
	}
	applyAiSharingPatch(&out, p)
	if p.BlockRemoteImages != nil {
		out.BlockRemoteImages = *p.BlockRemoteImages
	}
	if p.PhishingCheckEnabled != nil {
		out.PhishingCheckEnabled = *p.PhishingCheckEnabled
	}
	if p.LocalEncryptionEnabled != nil {
		out.LocalEncryptionEnabled = *p.LocalEncryptionEnabled
	}
	if p.AutoReply != nil {
		nextAR := *p.AutoReply
		nextAR.EnabledAtUnixMs = cur.AutoReply.EnabledAtUnixMs
		if nextAR.Enabled && !cur.AutoReply.Enabled {
			nextAR.EnabledAtUnixMs = time.Now().UnixMilli()
		}
		out.AutoReply = nextAR
	}
	if p.AttachmentCacheLimitGb != nil && (*p.AttachmentCacheLimitGb == 0 || *p.AttachmentCacheLimitGb >= 0.2 && *p.AttachmentCacheLimitGb <= 100) {
		out.AttachmentCacheLimitGb = *p.AttachmentCacheLimitGb
	}
	if p.McpEnabled != nil {
		out.McpEnabled = *p.McpEnabled
	}
	if p.McpPort != nil && ValidateMcpPort(*p.McpPort) == nil {
		out.McpPort = *p.McpPort
	}
	if p.McpPaused != nil {
		out.McpPaused = *p.McpPaused
	}
	if cur.AiProvider != out.AiProvider || cur.AiBaseURL != out.AiBaseURL {
		out.AgentOmniModel = ""
	}
	applyAgentSettingsPatch(&out, p)
	if p.OAuthGoogleClientID != nil {
		out.OAuthGoogleClientID = *p.OAuthGoogleClientID
	}
	if p.OAuthOutlookClientID != nil {
		out.OAuthOutlookClientID = *p.OAuthOutlookClientID
	}
	if omniScopeChanged(cur, out) {
		out.OmniRevision++
		// 已绑定服务商和模型的任务只随共享策略变化撤销授权。
		prior := cur
		prior.AiModel, prior.AiProvider, prior.AiBaseURL = out.AiModel, out.AiProvider, out.AiBaseURL
		if omniScopeChanged(prior, out) {
			out.AutomationRevision++
		}
	}
	return out
}
