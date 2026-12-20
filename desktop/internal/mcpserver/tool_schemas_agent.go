package mcpserver

func intProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func boolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func buildExtendedToolCatalog() []mcpToolSchema {
	return []mcpToolSchema{
		{
			Name:        "get_workspace_context",
			Description: "读取当前桌面工作区视图路由、选中目录、选中邮件/对话/日历日期（命中 OTP/敏感邮件时自动物理脱敏拦截）",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "ui_navigate",
			Description: "遥控 OmniMail 主界面切换至指定路由（邮件/对话/日历/通讯录）、邮件详情、联系人会话或日历日期",
			InputSchema: objSchema(map[string]any{
				"route":        strProp("mail | chat | calendar | contacts"),
				"folder":       strProp("可选邮件目录 inbox | sent | archive | starred | drafts"),
				"mailId":       strProp("可选在阅读器打开的邮件 ID"),
				"peerEmail":    strProp("可选在对话收件箱定位的联系人邮箱"),
				"calendarDate": strProp("可选跳转日历日期 YYYY-MM-DD"),
				"calendarView": strProp("可选日历视图模式 month | week | agenda"),
				"searchQuery":  strProp("可选填入搜索过滤关键词"),
			}, "route"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "ui_open_compose_prefill",
			Description: "创建或更新草稿（支持内联 calendarInvite 会议邀请）并立即在桌面端弹出可视化写信窗供用户审阅",
			InputSchema: objSchema(map[string]any{
				"draftId":       strProp("可选要更新的现有草稿 ID"),
				"mode":          strProp("new | reply | reply-all | forward"),
				"accountId":     strProp("可选发件邮箱账号 ID"),
				"replyToMailId": strProp("回复或转发的原邮件 ID"),
				"to":            strArrProp("收件人邮箱列表"),
				"cc":            strArrProp("抄送邮箱列表"),
				"bcc":           strArrProp("密送邮箱列表"),
				"subject":       strProp("邮件主题"),
				"body":          strProp("纯文本正文"),
				"calendarInvite": objSchema(map[string]any{
					"enabled":     boolProp("是否附加内联会议邀请"),
					"title":       strProp("会议标题"),
					"startAtMs":   intProp("开始时间 Unix 毫秒时间戳"),
					"endAtMs":     intProp("结束时间 Unix 毫秒时间戳"),
					"isAllDay":    boolProp("是否全天事件"),
					"timezone":    strProp("IANA 时区，如 Asia/Shanghai"),
					"location":    strProp("会议地点"),
					"meetingLink": strProp("视频会议链接（HTTPS/HTTP）"),
					"description": strProp("会议议程说明"),
				}),
			}),
			Annotations: localActionToolAnnotations(false),
		},
		{
			Name:        "ui_highlight_messages",
			Description: "在收件箱列表高亮聚焦指定邮件卡片集合（上限 50 封）并在顶部展示聚焦说明横幅",
			InputSchema: objSchema(map[string]any{
				"mailIds": strArrProp("要高亮聚焦的邮件 ID 列表（1~50）"),
				"reason":  strProp("聚焦原因说明，展示在收件箱顶部横幅"),
			}, "mailIds", "reason"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "list_calendar_events",
			Description: "查询本地日程、待办完成时间和会议冲突。用 nextCursor 续读。外部客户端单次日期范围最多 62 天。",
			InputSchema: objSchema(map[string]any{
				"startAtMs": intProp("窗口起始 Unix 毫秒时间戳"),
				"endAtMs":   intProp("窗口结束 Unix 毫秒时间戳"),
				"startDate": strProp("可选起始日期 YYYY-MM-DD 或 RFC3339"),
				"endDate":   strProp("可选结束日期 YYYY-MM-DD 或 RFC3339"),
				"accountId": strProp("可选筛选特定邮箱账号 ID"),
				"cursor":    strProp("上页的 nextCursor，保持原查询条件"),
				"pageSize":  intProp("指定时为 1~100 项"),
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "upsert_calendar_event",
			Description: "校验标题与时间区间后写入本地日程（source=\"agent\"）并实时刷新日历视图",
			InputSchema: objSchema(map[string]any{
				"uid":         strProp("可选日程 UID（更新已有日程时传入）"),
				"accountId":   strProp("可选挂载邮箱账号 ID"),
				"title":       strProp("日程标题"),
				"startAtMs":   intProp("起始时间 Unix 毫秒时间戳"),
				"endAtMs":     intProp("结束时间 Unix 毫秒时间戳"),
				"startTime":   strProp("可选起始时间 RFC3339"),
				"endTime":     strProp("可选结束时间 RFC3339"),
				"isAllDay":    boolProp("是否全天日程"),
				"timezone":    strProp("IANA 时区"),
				"location":    strProp("地点"),
				"meetingLink": strProp("会议链接"),
				"description": strProp("备注说明"),
			}, "title"),
			Annotations: localActionToolAnnotations(true),
		},
	}
}
