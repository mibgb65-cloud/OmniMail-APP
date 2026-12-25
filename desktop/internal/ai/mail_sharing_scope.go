package ai

import (
	"crypto/sha256"
	"fmt"

	"omnimail/internal/config"
)

// 新增共享字段时必须同步更新问答范围，避免缩小范围后把历史里出现的姓名等信息重新发送。
type mailSharingScope struct {
	MemoryHash string `json:"memoryHash,omitempty"`
	Subject    bool   `json:"subject"`
	Sender     bool   `json:"sender"`
	Recipients bool   `json:"recipients"`
	Cc         bool   `json:"cc"`
	SentAt     bool   `json:"sentAt"`
	Priority   bool   `json:"priority"`
	History    bool   `json:"history"`
}

func sharingScope(s config.AppSettings) mailSharingScope {
	scope := mailSharingScope{
		Subject: s.AiIncludeSenderAndAttachments, Sender: s.AiIncludeSenderName,
		Recipients: s.AiIncludeRecipientNames, Cc: s.AiIncludeCcNames,
		SentAt: s.AiIncludeSentAt, Priority: s.AiIncludePriority, History: s.AiIncludeChatHistory,
	}
	// 编辑或清空记忆后，旧回答可能带有原来的偏好。仅存摘要用于匹配。
	if s.AiPersonalMemory != "" {
		scope.MemoryHash = fmt.Sprintf("%x", sha256.Sum256([]byte(s.AiPersonalMemory)))
	}
	return scope
}

func (turn storedChatTurn) matchesScope(scope mailSharingScope) bool {
	if turn.Scope != nil {
		return *turn.Scope == scope
	}
	// 仅有主题标志的旧版本固定发送近期问答。更早的记录可能含附件预览，仅供本机查看。
	return turn.IncludesSubject != nil && scope == (mailSharingScope{Subject: *turn.IncludesSubject, History: true})
}
