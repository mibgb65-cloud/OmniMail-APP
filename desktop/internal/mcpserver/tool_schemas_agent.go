package mcpserver

func buildExtendedToolCatalog(client ClientKeyDTO) []mcpToolSchema {
	navFolders := []string{"inbox", "sent", "archive", "starred", "drafts"}
	if client.internalAgent {
		navFolders = append(navFolders, "spam", "trash")
	}
	return []mcpToolSchema{
		{
			Name:        "get_workspace_context",
			Description: "读取当前桌面工作空间所处页面（screen）、当前文件夹、选中邮件 ID/主题/发件人、选中联系人或日历日期；若选中邮件命中验证码或敏感保护则返回 sensitiveBlocked=true。处理“当前邮件/当前页面”任务时应先调用此工具。",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "ui_navigate",
			Description: "将 OmniMail 桌面主界面切换至指定视图并定位对象。仅在用户要求打开或跳转界面时调用；后台自动化不可调用。",
			InputSchema: objSchema(map[string]any{
				"route":        enumProp([]string{"mail", "chat", "calendar", "contacts"}, "必填，目标主视图：mail（邮件）、chat（对话）、calendar（日历）、contacts（通讯录）"),
				"folder":       enumProp(navFolders, "可选，仅 route=mail 时生效的目标文件夹"),
				"mailId":       strProp("打开具体邮件时必填。仅用于 route=mail，可传真实邮件 ID 或本次资料编号 S1、M1，优先于 folder 和 searchQuery"),
				"peerEmail":    strProp("可选，仅 route=chat 时定位的联系人邮箱地址"),
				"calendarDate": strProp("可选，仅 route=calendar 时跳转的日期，格式 YYYY-MM-DD"),
				"calendarView": enumProp([]string{"month", "week", "agenda"}, "可选，仅 route=calendar 时的视图模式"),
				"searchQuery":  strProp("可选，填入当前视图搜索框的关键词"),
			}, "route"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "ui_open_compose_prefill",
			Description: "创建或更新本地草稿（可选附带会议邀请）并立即在桌面端打开写信窗口供用户检查。需同时具备 ui_control 与 write_draft 权限；严禁传本机路径附件；后台自动化不可调用。",
			InputSchema: objSchema(map[string]any{
				"draftId":       strProp("可选，传入已有草稿 ID 时改为更新该草稿并打开"),
				"mode":          enumProp([]string{"new", "reply", "reply-all", "forward"}, "新建草稿类型，默认有 replyToMailId 时为 reply，否则为 new"),
				"accountId":     strProp("可选，发件邮箱 ID（由 list_accounts 返回）"),
				"replyToMailId": strProp("mode 为 reply/reply-all/forward 时必填，原邮件 ID；Omni 智能体也可传本次资料编号 S1、M1"),
				"to":            strArrProp("收件人邮箱地址数组"),
				"cc":            strArrProp("可选抄送邮箱地址数组"),
				"bcc":           strArrProp("可选密送邮箱地址数组"),
				"subject":       strProp("邮件主题"),
				"body":          strProp("纯文本正文"),
				"calendarInvite": objSchema(map[string]any{
					"enabled":     boolProp("是否附加内联会议邀请（填写 title 或 startAtMs 时自动启用）"),
					"title":       strProp("会议标题"),
					"startAtMs":   intProp("开始时间 Unix 毫秒时间戳，须小于 endAtMs；全天事件须为 UTC 零点整天毫秒"),
					"endAtMs":     intProp("结束时间 Unix 毫秒时间戳，须大于 startAtMs"),
					"isAllDay":    boolProp("是否全天事件"),
					"timezone":    strProp("IANA 时区，如 Asia/Shanghai"),
					"location":    strProp("会议地点"),
					"meetingLink": strProp("视频会议链接，仅支持 http:// 或 https://"),
					"description": strProp("会议议程说明"),
				}),
			}),
			Annotations: localActionToolAnnotations(false),
		},
		{
			Name:        "ui_highlight_messages",
			Description: "在收件箱列表中高亮聚焦 1 至 50 封邮件，并在顶部展示原因横幅。mailIds 必须来自查询结果或本次资料编号；后台自动化不可调用。",
			InputSchema: objSchema(map[string]any{
				"mailIds": strArrBoundsProp(1, 50, "必填，1 至 50 封待高亮的邮件 ID 列表（由 search_messages、search_mailbox 或 get_workspace_context 返回；Omni 智能体也可传本次资料编号 S1、M1）"),
				"reason":  map[string]any{"type": "string", "minLength": 1, "maxLength": 256, "description": "必填，展示在收件箱顶部横幅的聚焦原因说明（1 至 256 字符）"},
			}, "mailIds", "reason"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "list_calendar_events",
			Description: "按时间区间查询本地日历、待办完成时间（completedAtMs）与时间冲突（conflict）。不传起止时间时默认查今天起 7 天；外部客户端单次窗口最长 62 天。续读分页传 nextCursor 且必须保持原筛选条件不变。",
			InputSchema: objSchema(map[string]any{
				"startAtMs": intProp("可选，窗口起始 Unix 毫秒时间戳（优先于 startDate）"),
				"endAtMs":   intProp("可选，窗口结束 Unix 毫秒时间戳（优先于 endDate）"),
				"startDate": strProp("可选，窗口起始日期 YYYY-MM-DD 或 RFC3339（如 2026-12-20）"),
				"endDate":   strProp("可选，窗口结束日期 YYYY-MM-DD（含当日）或 RFC3339"),
				"accountId": strProp("可选，由 list_accounts 返回的邮箱 ID"),
				"cursor":    strProp("可选，上一页返回的 nextCursor，须保持原时间范围与 accountId 不变"),
				"pageSize":  intRangeProp(1, 100, "可选，每页 1 至 100 项（不传时单次最多返回 500 项）"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "upsert_calendar_event",
			Description: "新建或更新本地日历日程（来源标记为 agent）并刷新日历视图。开始时间（startAtMs/startTime）与结束时间（endAtMs/endTime）须各提供其一且结束晚于开始；全天日程起止须为 UTC 零点整天毫秒。传已有 uid 为更新，留空为新建。",
			InputSchema: objSchema(map[string]any{
				"uid":         strProp("可选，更新已有日程时传入原 uid（由 list_calendar_events 返回）；留空则新建"),
				"accountId":   strProp("可选，关联邮箱 ID（由 list_accounts 返回，省略时取首个授权邮箱）"),
				"title":       map[string]any{"type": "string", "minLength": 1, "maxLength": 200, "description": "必填，日程标题"},
				"startAtMs":   intProp("开始时间 Unix 毫秒时间戳（与 startTime 二选一，优先采用）"),
				"endAtMs":     intProp("结束时间 Unix 毫秒时间戳（与 endTime 二选一，优先采用）"),
				"startTime":   strProp("开始时间 RFC3339 或 YYYY-MM-DD（与 startAtMs 二选一）"),
				"endTime":     strProp("结束时间 RFC3339 或 YYYY-MM-DD（与 endAtMs 二选一）"),
				"isAllDay":    boolProp("是否全天日程（为 true 时起止时间戳须为 86400000 整数倍）"),
				"timezone":    strProp("可选 IANA 时区，如 Asia/Shanghai"),
				"location":    strProp("可选会议地点"),
				"meetingLink": strProp("可选视频会议链接（仅支持 http:// 或 https://）"),
				"description": strProp("可选备注说明"),
			}, "title"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "set_calendar_completed",
			Description: "标记本地日历日程/待办为已完成或恢复未完成状态。accountId 与 uid 必须来自 list_calendar_events 或 read_business_data(resource=\"todos\")。",
			InputSchema: objSchema(map[string]any{
				"accountId": strProp("必填，日程所属邮箱 ID"),
				"uid":       strProp("必填，日程/待办 UID"),
				"completed": boolProp("必填，true 标记为已完成，false 恢复为未完成"),
			}, "accountId", "uid", "completed"),
			Annotations: localActionToolAnnotations(true),
		},
	}
}
