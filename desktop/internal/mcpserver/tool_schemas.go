package mcpserver

type mcpToolAnnotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint"`
	DestructiveHint bool `json:"destructiveHint"`
	IdempotentHint  bool `json:"idempotentHint"`
	OpenWorldHint   bool `json:"openWorldHint"`
}

type mcpToolSchema struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	InputSchema map[string]any     `json:"inputSchema"`
	Annotations mcpToolAnnotations `json:"annotations"`
}

func readOnlyToolAnnotations() mcpToolAnnotations {
	return mcpToolAnnotations{ReadOnlyHint: true, DestructiveHint: false, IdempotentHint: true, OpenWorldHint: false}
}

func localActionToolAnnotations(idempotent bool) mcpToolAnnotations {
	return mcpToolAnnotations{ReadOnlyHint: false, DestructiveHint: false, IdempotentHint: idempotent, OpenWorldHint: false}
}

func objSchema(props map[string]any, req ...string) map[string]any {
	out := map[string]any{"type": "object", "properties": props}
	if len(req) > 0 {
		out["required"] = req
	}
	return out
}

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func strArrProp(desc string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": desc}
}

func buildToolCatalog() []mcpToolSchema {
	return append([]mcpToolSchema{
		automationSchema(),
		{
			Name:        "list_accounts",
			Description: "列出当前空间允许该密钥访问的常规邮箱账号及发件能力（不含 MuseMail 会话）",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "list_folders",
			Description: "读取指定或全部允许邮箱账号的文件夹计数",
			InputSchema: objSchema(map[string]any{"accountId": strProp("可选邮箱账号 ID")}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "search_messages",
			Description: "检索本地邮件元数据与摘要（支持 from:/to:/has:attachment/is:unread，单页上限 50）",
			InputSchema: objSchema(map[string]any{
				"query":     strProp("搜索关键词与操作符"),
				"accountId": strProp("可选限定邮箱账号 ID"),
				"folder":    strProp("可选目录 inbox/sent/archive/starred/all"),
				"cursor":    strProp("分页游标"),
				"pageSize":  map[string]any{"type": "integer", "description": "每页数量（1~50）"},
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "get_thread",
			Description: "读取邮件会话正文与附件 ID。附件内容请继续调用 read_attachment，无需用户重新上传。内置智能体可读取完整业务资料。",
			InputSchema: objSchema(map[string]any{"id": strProp("邮件 ID 或会话 threadId")}, "id"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "search_contacts",
			Description: "按姓名、主邮箱、备用邮箱、公司或备注查询联系人。用 nextCursor 继续读取。",
			InputSchema: objSchema(map[string]any{"query": strProp("搜索关键词"), "cursor": strProp("上一页 nextCursor"), "pageSize": intProp("每页 1~100 项")}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "create_draft",
			Description: "创建新邮件、回复或转发草稿（禁止附加任意本地路径文件）",
			InputSchema: objSchema(map[string]any{
				"mode":          strProp("new | reply | reply-all | forward"),
				"accountId":     strProp("发件邮箱账号 ID"),
				"replyToMailId": strProp("回复或转发的原邮件 ID"),
				"to":            strArrProp("收件人列表"),
				"cc":            strArrProp("抄送列表"),
				"bcc":           strArrProp("密送列表"),
				"subject":       strProp("邮件主题"),
				"body":          strProp("纯文本正文"),
			}),
			Annotations: localActionToolAnnotations(false),
		},
		{
			Name:        "update_draft",
			Description: "更新现有本地草稿",
			InputSchema: objSchema(map[string]any{
				"draftId":   strProp("草稿 ID"),
				"accountId": strProp("可选发件账号 ID"),
				"to":        strArrProp("收件人列表"),
				"cc":        strArrProp("抄送列表"),
				"bcc":       strArrProp("密送列表"),
				"subject":   strProp("邮件主题"),
				"body":      strProp("纯文本正文"),
			}, "draftId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "list_drafts",
			Description: "列出允许账号范围内的本地草稿摘要",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "get_draft",
			Description: "读取指定本地草稿详情",
			InputSchema: objSchema(map[string]any{"draftId": strProp("草稿 ID")}, "draftId"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "delete_draft",
			Description: "删除指定本地草稿（仅草稿，不提供任何邮件永久删除能力）",
			InputSchema: objSchema(map[string]any{"draftId": strProp("草稿 ID")}, "draftId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "open_draft_in_app",
			Description: "唤醒 OmniMail 主窗口并在写信弹窗中打开指定草稿供人工确认",
			InputSchema: objSchema(map[string]any{"draftId": strProp("草稿 ID")}, "draftId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "send_draft",
			Description: "按客户端发信策略发起桌面审批或受控队列发信",
			InputSchema: objSchema(map[string]any{"draftId": strProp("草稿 ID")}, "draftId"),
			Annotations: localActionToolAnnotations(false),
		},
		{
			Name:        "get_outbox_status",
			Description: "查询 approvalId 或 outboxJobId 的审批与投递状态",
			InputSchema: objSchema(map[string]any{
				"approvalId":  strProp("发信审批单 ID"),
				"outboxJobId": strProp("发件队列任务 ID"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "cancel_outbox_job",
			Description: "在撤回窗口内取消待发任务或撤回尚未处理的发信审批单",
			InputSchema: objSchema(map[string]any{
				"approvalId":  strProp("发信审批单 ID"),
				"outboxJobId": strProp("发件队列任务 ID"),
			}),
			Annotations: localActionToolAnnotations(true),
		},
	}, append(buildExtendedToolCatalog(), buildBusinessToolCatalog()...)...)
}
