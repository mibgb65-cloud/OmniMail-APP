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
			ScopeWriteDraft, ScopeSendMail, ScopeUIControl, ScopeReadCalendar, ScopeWriteCalendar,
			ScopeProposeAutomation, ScopeManageMail, ScopeManageSettings,
		},
		CreatedAt: now, UpdatedAt: now,
	}
}

type AgentToolInfo struct {
	Name         string `json:"name"`
	ReadOnly     bool   `json:"readOnly"`
	Approval     bool   `json:"approval"`
	Scope        string `json:"scope"`
	ExtraScope   string `json:"extraScope,omitempty"`
	InternalOnly bool   `json:"internalOnly"`
	AllAccounts  bool   `json:"allAccounts"`
	Background   bool   `json:"background"`
	HTTP         string `json:"http,omitempty"`
}

func (m *Manager) AgentTools() []AgentToolInfo {
	client := internalAgentClient("", "", "", 0)
	catalog := m.visibleTools(client)
	routes := m.toolRoutes()
	background := client
	background.automated = true
	limited := client
	limited.AllAccounts = false
	tools := make([]AgentToolInfo, 0, len(catalog))
	for _, tool := range catalog {
		route := routes[tool.Name]
		tools = append(tools, AgentToolInfo{
			Name:         tool.Name,
			ReadOnly:     tool.Annotations.ReadOnlyHint,
			Approval:     tool.Name == "send_draft" && client.SendPolicy == SendPolicyApproval,
			Scope:        route.scope,
			ExtraScope:   route.extraScope,
			InternalOnly: route.internalOnly,
			AllAccounts:  !canCallRoute(limited, route),
			Background:   !blockedInBackground(background, tool.Name),
			HTTP:         localAPIEndpoint(tool.Name),
		})
	}
	return tools
}

// 运行预设任务只向用户点名的外部客户端开放。目录可展示该权限，内置会话没有此权限。
func (m *Manager) PermissionTools() []AgentToolInfo {
	schema := runAutomationSchema()
	return append(m.AgentTools(), AgentToolInfo{Name: schema.Name, Scope: ScopeRunAutomation})
}

// 执行预设任务可能涉及写操作，保留外部客户端专用的权限和工具标注；同时为当前客户端收窄动态枚举。
func clientCatalog(client ClientKeyDTO) []mcpToolSchema {
	catalog := buildToolCatalogForClient(client)
	if !client.internalAgent && client.Transport == TransportMCP && clientHasScope(client, ScopeRunAutomation) {
		return append(catalog, runAutomationSchema())
	}
	return catalog
}
