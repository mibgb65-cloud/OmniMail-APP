package mcpserver

func buildWorkspaceReadCatalog() []mcpToolSchema {
	draft := materialSchema("attachmentId", "get_draft 返回的草稿附件 ID")
	draft["draftId"] = strProp("草稿 ID")
	linked := materialSchema("attachmentId", "读取 WorkBuddy 附件时使用的附件 ID")
	linked["resource"] = map[string]any{
		"type":        "string",
		"enum":        []string{"workbuddy_accounts", "workbuddy_messages", "workbuddy_message", "workbuddy_attachment", "muse_status", "muse_threads", "muse_thread"},
		"description": "接入邮箱业务资源，先读取账号或连接状态，再按需读取邮件和附件",
	}
	linked["accountId"], linked["aliasId"] = strProp("WorkBuddy 账号 ID"), strProp("WorkBuddy 邮箱别名 ID")
	linked["messageId"], linked["threadId"] = strProp("WorkBuddy 邮件 ID"), strProp("Muse 会话 ID")
	linked["direction"] = map[string]any{"type": "string", "enum": []string{"inbox", "sent"}, "description": "收件或发件，默认 inbox"}
	linked["query"], linked["cursor"], linked["pageSize"] = strProp("WorkBuddy 邮件检索关键词"), strProp("上页返回的游标"), intProp("WorkBuddy 每页 1~100 项")
	return []mcpToolSchema{
		{
			Name:        "list_conversations",
			Description: "分页查询完整联系人对话、多人讨论与通知会话，可读取历史往来并获取全部相关邮件和共享附件。",
			InputSchema: objSchema(map[string]any{
				"query": strProp("可选联系人、主题或内容关键词"), "accountId": strProp("可选邮箱账号"),
				"cursor": strProp("上页 nextCursor"), "pageSize": intProp("每页 1~100 项"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "get_conversation",
			Description: "读取联系人或群聊对话详情与共享资料。hasMoreOlder=true 时把 nextBeforeCursor 作为 beforeCursor 继续读取更早往来。",
			InputSchema: objSchema(map[string]any{
				"peerKey": strProp("list_conversations 返回的 peerKey"), "accountId": strProp("可选邮箱账号"),
				"beforeCursor": strProp("上页 nextBeforeCursor"), "limit": intProp("续读页大小 1~100"),
			}, "peerKey"),
			Annotations: readOnlyToolAnnotations(),
		},
		{Name: "read_draft_attachment", Description: "直接读取用户已加入草稿的附件，支持 Office、PDF、文本和图片，无需再次上传。", InputSchema: objSchema(draft, "draftId", "attachmentId"), Annotations: readOnlyToolAnnotations()},
		{Name: "read_linked_mailbox", Description: "读取平台已连接的 WorkBuddy 邮箱与 Muse 会话。支持 WorkBuddy 收发件检索、详情、附件原文，以及 Muse 会话列表与正文。独立于桌面浏览器当前选中项。", InputSchema: objSchema(linked, "resource"), Annotations: readOnlyToolAnnotations()},
	}
}
