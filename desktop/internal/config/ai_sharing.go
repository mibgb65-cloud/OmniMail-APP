package config

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

// 个人记忆和本次方向都允许多行文本，拒绝隐藏控制符和超长输入。
func ValidAiText(text string, limit int) bool {
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > limit || strings.Contains(text, "PRIVATE KEY-----") {
		return false
	}
	for _, r := range text {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	return true
}

func normalizeAiMemory(text string) (string, error) {
	if !ValidAiText(text, 2000) {
		return "", apperr.New(apperr.CodeInvalidInput, "个性化记忆最多 2000 字，请移除控制字符或私钥")
	}
	return strings.TrimSpace(text), nil
}

// 沿用旧版的主题开关。其他每个字段都独立保存，缺省补丁沿用当前空间的选择。
func applyAiSharingPatch(out *AppSettings, p AppSettingsPatch) {
	if p.OmniMemory != nil {
		out.OmniMemory = *p.OmniMemory
	}
	if p.OmniAdvancedPermissions != nil {
		out.OmniAdvancedPermissions = *p.OmniAdvancedPermissions
	}
	if p.AiPersonalMemory != nil {
		out.AiPersonalMemory = *p.AiPersonalMemory
	}
	if p.AiIncludeSenderAndAttachments != nil {
		out.AiIncludeSenderAndAttachments = *p.AiIncludeSenderAndAttachments
	}
	if p.AiIncludeSenderName != nil {
		out.AiIncludeSenderName = *p.AiIncludeSenderName
	}
	if p.AiIncludeRecipientNames != nil {
		out.AiIncludeRecipientNames = *p.AiIncludeRecipientNames
	}
	if p.AiIncludeCcNames != nil {
		out.AiIncludeCcNames = *p.AiIncludeCcNames
	}
	if p.AiIncludeSentAt != nil {
		out.AiIncludeSentAt = *p.AiIncludeSentAt
	}
	if p.AiIncludePriority != nil {
		out.AiIncludePriority = *p.AiIncludePriority
	}
	if p.AiIncludeChatHistory != nil {
		out.AiIncludeChatHistory = *p.AiIncludeChatHistory
	}
}

// 关闭再打开历史、切换服务后切回原服务，都需要新的授权范围。
func omniScopeChanged(a, b AppSettings) bool {
	return a.AiEnabled != b.AiEnabled || a.OmniMemory != b.OmniMemory ||
		a.OmniAdvancedPermissions != b.OmniAdvancedPermissions ||
		a.AiPersonalMemory != b.AiPersonalMemory || a.AiIncludeChatHistory != b.AiIncludeChatHistory ||
		a.AiIncludeSenderAndAttachments != b.AiIncludeSenderAndAttachments || a.AiIncludeSenderName != b.AiIncludeSenderName ||
		a.AiIncludeRecipientNames != b.AiIncludeRecipientNames || a.AiIncludeCcNames != b.AiIncludeCcNames ||
		a.AiIncludeSentAt != b.AiIncludeSentAt || a.AiIncludePriority != b.AiIncludePriority ||
		a.AiRequireConfirmEachTime != b.AiRequireConfirmEachTime || a.AiProvider != b.AiProvider ||
		a.AiModel != b.AiModel || a.AiBaseURL != b.AiBaseURL || a.AgentKnowledgeDir != b.AgentKnowledgeDir
}
