package mcpserver

func buildToolCatalog() []mcpToolSchema {
	return buildToolCatalogForClient(internalAgentClient("", "", "", 0))
}

func buildToolCatalogForClient(client ClientKeyDTO) []mcpToolSchema {
	searchFolders := []string{"inbox", "sent", "archive", "starred", "all"}
	searchFolderDesc := "可选文件夹过滤；外部客户端禁止传 spam 或 trash（留空默认检索常规文件夹）"
	if client.internalAgent {
		searchFolders = []string{"inbox", "sent", "archive", "starred", "drafts", "spam", "trash", "all"}
		searchFolderDesc = "可选文件夹过滤（留空默认检索常规文件夹，all 包含全部文件夹）"
	}
	core := []mcpToolSchema{
		automationSchema(),
		{
			Name:        "list_accounts",
			Description: "列出当前工作空间允许访问的常规邮箱账户、协议与发件能力（不含 Muse Mail）。返回的 id 即后续工具使用的 accountId，切勿将邮箱地址直接当 accountId。",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "list_folders",
			Description: "读取指定或全部授权邮箱的文件夹总计与未读计数。传单个 accountId 时还会返回各标签计数；如需云端自定义 IMAP 目录标识（imap:...），请调用 read_business_data(resource=\"imap_folders\")。",
			InputSchema: objSchema(map[string]any{"accountId": strProp("可选，由 list_accounts 返回的邮箱 ID；省略时返回全部授权邮箱汇总计数")}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "search_messages",
			Description: "检索本地邮件元数据（同时具备 read_body 权限时检索正文并返回 snippet）。query 仅支持自由关键词及以下操作符：from:、to:、has:attachment、is:unread、is:starred、label:、in:；不支持 after:/before:。返回 items（含 id/threadId/accountId）与 nextCursor。",
			InputSchema: objSchema(map[string]any{
				"query":     strProp("可选搜索词，可组合 from:、to:、has:attachment、is:unread、is:starred、label:、in:（如 from:alice 发票 has:attachment）"),
				"accountId": strProp("可选，由 list_accounts 返回的邮箱 ID，切勿传邮箱地址"),
				"folder":    enumProp(searchFolders, searchFolderDesc),
				"cursor":    strProp("可选，上一页返回的 nextCursor；翻页时须保持其余筛选条件不变"),
				"order":     enumProp([]string{"desc", "asc"}, "按收信时间排序，desc 最新优先（默认），asc 最早优先。续页须保持排序不变"),
				"pageSize":  intRangeProp(1, 50, "每页数量（1 至 50，默认 50）"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "get_thread",
			Description: "按邮件 ID 或会话 threadId 读取整组往来邮件的净化纯文本正文、收发件人及附件元信息（含 attachmentId）。如需读取附件文件内容，请继续调用 read_attachment，切勿要求用户上传。",
			InputSchema: objSchema(map[string]any{"id": strProp("必填，由 search_messages、search_mailbox、get_workspace_context 返回的邮件 id 或 threadId；Omni 智能体也可传本次资料编号 S1、M1")}, "id"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "search_contacts",
			Description: "按姓名、主邮箱、备用邮箱、公司或备注分页查询工作空间联系人（需授权全部常规邮箱）。返回 contacts 与 nextCursor；如需查询 263 企业通讯录，请用 read_business_data(resource=\"enterprise_contacts\")。",
			InputSchema: objSchema(map[string]any{
				"query":    strProp("可选搜索关键词，留空返回全部联系人"),
				"cursor":   strProp("可选，上一页返回的 nextCursor"),
				"pageSize": intRangeProp(1, 100, "每页数量（1 至 100，默认 30）"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "create_draft",
			Description: "创建本地新邮件、回复或转发草稿并返回 draftId。严禁传入本机文件路径附件（如需附件请在桌面写信窗口添加）。mode 为 reply/reply-all/forward 时 replyToMailId 必填。",
			InputSchema: objSchema(map[string]any{
				"mode":          enumProp([]string{"new", "reply", "reply-all", "forward"}, "草稿类型，默认 new；为 reply/reply-all/forward 时必须提供 replyToMailId"),
				"accountId":     strProp("可选发件邮箱 ID（由 list_accounts 返回）；mode=new 留空时默认取首个授权邮箱"),
				"replyToMailId": strProp("mode 为 reply/reply-all/forward 时必填，原邮件 ID（由 search_messages 或 search_mailbox 返回；Omni 智能体也可传本次资料编号 S1、M1）"),
				"to":            strArrProp("收件人邮箱地址数组，如 [\"alice@example.com\"]"),
				"cc":            strArrProp("可选抄送邮箱地址数组"),
				"bcc":           strArrProp("可选密送邮箱地址数组"),
				"subject":       strProp("邮件主题（回复/转发留空时自动沿用原主题）"),
				"body":          strProp("纯文本正文（回复模式下自动拼接在引用原文之前）"),
			}),
			Annotations: localActionToolAnnotations(false),
		},
		{
			Name:        "update_draft",
			Description: "按 draftId 局部更新已有本地草稿（仅传需修改的字段；传入 to/cc/bcc 数组将整体替换该栏）。严禁传入本机文件路径附件。",
			InputSchema: objSchema(map[string]any{
				"draftId":   strProp("必填，由 list_drafts 或 create_draft 返回的草稿 ID"),
				"accountId": strProp("可选，新的发件邮箱 ID（由 list_accounts 返回）"),
				"to":        strArrProp("可选，新的收件人邮箱地址数组"),
				"cc":        strArrProp("可选，新的抄送邮箱地址数组"),
				"bcc":       strArrProp("可选，新的密送邮箱地址数组"),
				"subject":   strProp("可选，新的邮件主题"),
				"body":      strProp("可选，新的纯文本正文"),
			}, "draftId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "list_drafts",
			Description: "列出授权邮箱范围内的本地草稿摘要（返回 id、accountId、mode、to、subject、savedAt），用于获取 draftId。",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "get_draft",
			Description: "按 draftId 读取单封本地草稿的完整内容、收件人、附件元信息及会议邀请。",
			InputSchema: objSchema(map[string]any{"draftId": strProp("必填，由 list_drafts 或 create_draft 返回的草稿 ID")}, "draftId"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "delete_draft",
			Description: "删除指定的本地草稿（仅限草稿，不提供任何已收/已发邮件的永久删除能力）。后台自动化不可调用。",
			InputSchema: objSchema(map[string]any{"draftId": strProp("必填，由 list_drafts 返回的草稿 ID")}, "draftId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "open_draft_in_app",
			Description: "唤醒 OmniMail 桌面主窗口并在写信窗口中打开指定草稿供人工审阅、添加附件或发送。后台自动化不可调用。",
			InputSchema: objSchema(map[string]any{"draftId": strProp("必填，草稿 ID")}, "draftId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "send_draft",
			Description: "按当前密钥策略提交草稿发送：默认生成 10 分钟桌面审批请求（返回 status=pending_approval 与 approvalId）；仅限额直发策略会直接入队（返回 status=queued 与 jobId，保留至少 10 秒撤销期）。含本地附件的草稿将被拦截，请改调 open_draft_in_app。",
			InputSchema: objSchema(map[string]any{"draftId": strProp("必填，已有收件人的草稿 ID（由 create_draft/list_drafts 返回）")}, "draftId"),
			Annotations: localActionToolAnnotations(false),
		},
		{
			Name:        "get_outbox_status",
			Description: "查询发件审批或发件箱投递状态（approvalId 与 outboxJobId 至少传其一）。返回 state（pending_approval/approved/rejected/expired 或 undo_pending/scheduled/sending/sent/failed/canceled）。",
			InputSchema: objSchema(map[string]any{
				"approvalId":  strProp("可选，由 send_draft 返回的审批请求 ID（与 outboxJobId 至少传其一）"),
				"outboxJobId": strProp("可选，由 send_draft 或审批结果返回的发件箱任务 ID（与 approvalId 至少传其一）"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "cancel_outbox_job",
			Description: "撤销尚未处理的发件审批请求，或在撤销倒计时内取消待发送任务并还原为草稿（approvalId 与 outboxJobId 至少传其一）。后台自动化不可调用。",
			InputSchema: objSchema(map[string]any{
				"approvalId":  strProp("可选，待审批请求 ID（与 outboxJobId 至少传其一）"),
				"outboxJobId": strProp("可选，可撤销期内的发件箱任务 ID（与 approvalId 至少传其一）"),
			}),
			Annotations: localActionToolAnnotations(true),
		},
	}
	all := append(core, buildExtendedToolCatalog(client)...)
	if client.internalAgent && !client.automated {
		all = append(all, automationEditorSchemas()...)
	}
	all = append(all, buildBusinessToolCatalog(client)...)
	return append(all, buildManageToolCatalog()...)
}
