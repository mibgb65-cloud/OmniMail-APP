package config

// 沿用旧版的主题开关。其他每个字段都独立保存，缺省补丁沿用当前空间的选择。
func applyAiSharingPatch(out *AppSettings, p AppSettingsPatch) {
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
