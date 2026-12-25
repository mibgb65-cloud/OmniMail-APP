package mcpserver

import (
	"fmt"
	"omnimail/internal/events"
)

func (m *Manager) emitApprovalUpdated(approvalID, draftID, state, jobID string) {
	if m.bus != nil {
		m.bus.Emit(events.McpApprovalUpdated, events.McpApprovalUpdatedPayload{
			ApprovalID: approvalID, DraftID: draftID, State: state, OutboxJob: jobID,
		})
	}
}

func (m *Manager) wakeDesktopWindow() {
	m.mu.Lock()
	fn := m.wakeWindowFn
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (m *Manager) notifyApprovalRequest(clientName string) {
	m.mu.Lock()
	fn := m.notifyFn
	m.mu.Unlock()
	if fn != nil {
		name := firstNonEmpty(clientName, "外部 Agent")
		fn("OmniMail · 发信审批请求", fmt.Sprintf("来源 %s 请求发送邮件，请在桌面端核对并确认", name))
	}
}
