package mcpserver

import (
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func buildSafePreferencesPatch(
	gctx *GuardContext,
	defaultSendAccountID *string,
	lockReplyToOriginalAccount *bool,
	undoSendSeconds *int,
	autoAppendSignature *bool,
	syncIntervalMinutes *int,
	offlineRetentionDays *int,
	imapIdle *bool,
	calendarReminders *bool,
	calendarCountdown *bool,
	showDesktopNotifications *bool,
	threadOrder *string,
	composeDisplayMode *string,
	spamTrashPosition *string,
	mailListStyle *string,
	aiPersonalMemory *string,
	omniMemory *bool,
	aiAutoSummarizeOnOpen *bool,
) (config.AppSettingsPatch, []string, error) {
	var patch config.AppSettingsPatch
	changed := []string{}
	if defaultSendAccountID != nil {
		accID := strings.TrimSpace(*defaultSendAccountID)
		if accID != "" {
			_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
			if err != nil {
				return patch, nil, err
			}
			if _, ok := allowedMap[accID]; !ok {
				return patch, nil, apperr.New(apperr.CodeInvalidInput, "defaultSendAccountId 须为空或当前工作空间内有效的常规邮箱 ID")
			}
		}
		patch.DefaultSendAccountID = &accID
		changed = append(changed, "defaultSendAccountId")
	}
	if lockReplyToOriginalAccount != nil {
		patch.LockReplyToOriginalAccount = lockReplyToOriginalAccount
		changed = append(changed, "lockReplyToOriginalAccount")
	}
	if undoSendSeconds != nil {
		if *undoSendSeconds != 5 && *undoSendSeconds != 10 && *undoSendSeconds != 20 {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "undoSendSeconds 仅支持 5、10 或 20")
		}
		patch.UndoSendSeconds = undoSendSeconds
		changed = append(changed, "undoSendSeconds")
	}
	if autoAppendSignature != nil {
		patch.AutoAppendSignature = autoAppendSignature
		changed = append(changed, "autoAppendSignature")
	}
	if syncIntervalMinutes != nil {
		if *syncIntervalMinutes < 1 || *syncIntervalMinutes > 120 {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "syncIntervalMinutes 须在 1 至 120 分钟之间")
		}
		patch.SyncIntervalMinutes = syncIntervalMinutes
		changed = append(changed, "syncIntervalMinutes")
	}
	if offlineRetentionDays != nil {
		if !config.IsValidOfflineRetentionDays(*offlineRetentionDays) {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "offlineRetentionDays 仅支持 0（全部历史）、30、90、180 或 365")
		}
		patch.OfflineRetentionDays = offlineRetentionDays
		changed = append(changed, "offlineRetentionDays")
	}
	if imapIdle != nil {
		patch.ImapIdle = imapIdle
		changed = append(changed, "imapIdle")
	}
	if calendarReminders != nil {
		patch.CalendarReminders = calendarReminders
		changed = append(changed, "calendarReminders")
	}
	if calendarCountdown != nil {
		patch.CalendarCountdown = calendarCountdown
		changed = append(changed, "calendarCountdown")
	}
	if showDesktopNotifications != nil {
		patch.ShowDesktopNotifications = showDesktopNotifications
		changed = append(changed, "showDesktopNotifications")
	}
	if threadOrder != nil {
		v := strings.TrimSpace(*threadOrder)
		if v != config.ThreadNewestFirst && v != config.ThreadOldestFirst {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "threadOrder 仅支持 desc（最新在前）或 asc（最早在前）")
		}
		patch.ThreadOrder = &v
		changed = append(changed, "threadOrder")
	}
	if composeDisplayMode != nil {
		v := strings.TrimSpace(*composeDisplayMode)
		if v != config.ComposeDisplayPane && v != config.ComposeDisplayPopup {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "composeDisplayMode 仅支持 pane（阅读区）或 popup（独立窗口）")
		}
		patch.ComposeDisplayMode = &v
		changed = append(changed, "composeDisplayMode")
	}
	if spamTrashPosition != nil {
		v := strings.TrimSpace(*spamTrashPosition)
		if v != config.SpamTrashAfterArchive && v != config.SpamTrashAtBottom {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "spamTrashPosition 仅支持 archive（归档下方）或 bottom（侧边栏底部）")
		}
		patch.SpamTrashPosition = &v
		changed = append(changed, "spamTrashPosition")
	}
	if mailListStyle != nil {
		v := strings.TrimSpace(*mailListStyle)
		if !config.IsValidMailListStyle(v) {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "mailListStyle 仅支持 card（卡片）或 divider（分隔线）")
		}
		patch.MailListStyle = &v
		changed = append(changed, "mailListStyle")
	}
	if aiPersonalMemory != nil {
		v := strings.TrimSpace(*aiPersonalMemory)
		if !utf8.ValidString(v) || utf8.RuneCountInString(v) > 2000 {
			return patch, nil, apperr.New(apperr.CodeInvalidInput, "aiPersonalMemory 长度不能超过 2000 个字符")
		}
		patch.AiPersonalMemory = &v
		changed = append(changed, "aiPersonalMemory")
	}
	if omniMemory != nil {
		patch.OmniMemory = omniMemory
		changed = append(changed, "omniMemory")
	}
	if aiAutoSummarizeOnOpen != nil {
		patch.AiAutoSummarizeOnOpen = aiAutoSummarizeOnOpen
		changed = append(changed, "aiAutoSummarizeOnOpen")
	}
	return patch, changed, nil
}
