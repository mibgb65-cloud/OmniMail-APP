package mcpserver

func buildWorkspaceReadCatalog() []mcpToolSchema {
	draft := materialSchema("attachmentId", "必填，由 get_draft 返回的草稿附件 ID")
	draft["draftId"] = strProp("必填，草稿 ID（由 list_drafts 返回）")

	linked := materialSchema("attachmentId", "仅 resource=workbuddy_attachment 时必填，WorkBuddy 附件 ID")
	linked["resource"] = enumProp(
		[]string{"workbuddy_accounts", "workbuddy_messages", "workbuddy_message", "workbuddy_attachment", "muse_status", "muse_threads", "muse_thread"},
		"必填，各资源所需参数：workbuddy_accounts(可选 accountId)；workbuddy_messages(accountId+可选 aliasId/direction/query/cursor/pageSize)；workbuddy_message(accountId+messageId)；workbuddy_attachment(accountId+messageId+attachmentId)；muse_status(无)；muse_threads(可选 cursor)；muse_thread(threadId)",
	)
	linked["accountId"] = strProp("WorkBuddy 账户 ID（先调 resource=workbuddy_accounts 获取）")
	linked["aliasId"] = strProp("可选，WorkBuddy 邮箱别名 ID")
	linked["messageId"] = strProp("workbuddy_message / workbuddy_attachment 必填，WorkBuddy 邮件 ID")
	linked["threadId"] = strProp("muse_thread 必填，由 muse_threads 返回的 Muse 会话 ID")
	linked["direction"] = enumProp([]string{"inbox", "sent"}, "仅 workbuddy_messages 可用，默认 inbox")
	linked["query"] = strProp("仅 workbuddy_messages 可用，邮件检索关键词")
	linked["cursor"] = strProp("可选，上一页返回的游标")
	linked["pageSize"] = intRangeProp(1, 100, "仅 workbuddy_messages 可用，每页 1 至 100 项，默认 50")

	return []mcpToolSchema{
		{
			Name:        "list_conversations",
			Description: "分页查找联系人个人对话、多人讨论与通知订阅会话（内置会话专用），返回 peerKey 供 get_conversation 读取完整往来。",
			InputSchema: objSchema(map[string]any{
				"query":     strProp("可选，联系人姓名、邮箱、主题或内容关键词"),
				"accountId": strProp("可选，邮箱 ID（由 list_accounts 返回）"),
				"cursor":    strProp("可选，上一页返回的 nextCursor；翻页须保持 query 与 accountId 不变"),
				"pageSize":  intRangeProp(1, 100, "可选，每页 1 至 100 项，默认 50"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "get_conversation",
			Description: "按 peerKey 读取联系人或多人讨论的完整往来邮件与共享附件（内置会话专用）。hasMoreOlder=true 时将 nextBeforeCursor 作为 beforeCursor 续读更早消息。",
			InputSchema: objSchema(map[string]any{
				"peerKey":      strProp("必填，由 list_conversations 返回的 peerKey"),
				"accountId":    strProp("可选，限定单个邮箱 ID"),
				"beforeCursor": strProp("可选，续读更早往来时传入上页返回的 nextBeforeCursor"),
				"limit":        intRangeProp(1, 100, "可选，续读页大小（1 至 100）"),
			}, "peerKey"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "read_draft_attachment",
			Description: "读取已添加到本地草稿的附件内容（内置会话专用，支持 Office/PDF/文本/图片与分段续读）。",
			InputSchema: objSchema(draft, "draftId", "attachmentId"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "read_linked_mailbox",
			Description: "读取已连接的 WorkBuddy 智能体邮箱与 Muse Mail 会话（内置会话专用）。请先查 workbuddy_accounts 或 muse_status，再按 resource 对应参数读取列表、详情或附件。",
			InputSchema: objSchema(linked, "resource"),
			Annotations: readOnlyToolAnnotations(),
		},
	}
}
