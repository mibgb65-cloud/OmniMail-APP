package mcpserver

// 内置会话与工具浏览共用同一个权限模板。仅查看目录不签发凭据，也不启动监听。
func internalAgentClient(shadowID, display, preset string, now int64) ClientKeyDTO {
	return ClientKeyDTO{
		internalAgent: true,
		ID:            shadowID, Name: display, Preset: preset, TokenPrefix: "om_mcp_ephemeral***",
		AllAccounts: true, AllowedAccountIDs: []string{}, Transport: TransportMCP,
		AllowOTPPlaintext: false, SendPolicy: SendPolicyApproval, HourlySendLimit: 10,
		Scopes: []string{
			ScopeReadMeta, ScopeReadBody, ScopeReadFolders, ScopeReadContacts,
			ScopeReadAttachments, ScopeReadKnowledge, ScopeReadBusiness,
			ScopeWriteDraft, ScopeSendMail, ScopeUIControl, ScopeReadCalendar, ScopeWriteCalendar, ScopeProposeAutomation,
		},
		CreatedAt: now, UpdatedAt: now,
	}
}

type AgentToolInfo struct {
	Name     string `json:"name"`
	ReadOnly bool   `json:"readOnly"`
	Approval bool   `json:"approval"`
}

func (m *Manager) AgentTools() []AgentToolInfo {
	client := internalAgentClient("", "", "", 0)
	catalog := m.visibleTools(client)
	tools := make([]AgentToolInfo, 0, len(catalog))
	for _, tool := range catalog {
		tools = append(tools, AgentToolInfo{Name: tool.Name, ReadOnly: tool.Annotations.ReadOnlyHint, Approval: tool.Name == "send_draft" && client.SendPolicy == SendPolicyApproval})
	}
	return tools
}
