package mcpserver

import "omnimail/internal/config"

func buildManageToolCatalog() []mcpToolSchema {
	ruleFields := []string{
		"sender", "from", "sender_email", "sender_domain", "company", "contact_group", "recipient_group",
		"recipient", "to", "cc", "subject", "body", "attachment_ext", "attachment_name", "language",
		"kind", "when", "account", "contact", "has_attachment", "vip", "direct", "cc_only",
		"automated", "reply", "forward", "invitation", "attachment_count", "attachment_size",
		"hour", "weekday", "participant_count",
	}
	ruleOperators := []string{
		"contains", "not_contains", "equals", "not_equals", "starts_with", "ends_with",
		"in", "not_in", "contains_any", "regex", "gt", "gte", "lt", "lte",
	}
	ruleActionTypes := []string{"move", "archive", "mark_read", "star", "add_label", "trash", "mark_spam", "record"}

	return []mcpToolSchema{
		{
			Name:        "update_messages",
			Description: "批量整理 1 至 50 封授权邮件：标已读/未读、标星/取消标星、归档或移动文件夹、贴标/去标、设置或取消推迟提醒（至少指定一项操作）。严禁永久删除邮件；移动到自定义 IMAP 目录前请先调 read_business_data(resource=\"imap_folders\") 获取真实 folderId（imap:...）。",
			InputSchema: objSchema(map[string]any{
				"mailIds":        strArrBoundsProp(1, 50, "必填，1 至 50 封邮件 ID（由 search_messages、search_mailbox 或 get_workspace_context 返回；Omni 智能体也可传本次资料编号 S1、M1）"),
				"read":           boolProp("可选，true 标为已读，false 标为未读"),
				"starred":        boolProp("可选，true 标星，false 取消标星"),
				"moveToFolder":   strProp("可选，目标文件夹：标准目录 inbox/archive/trash/spam，或同邮箱真实 imap:... 目录标识"),
				"addLabelIds":    strArrProp("可选，要添加的真实标签 ID 数组（先调 read_business_data(resource=\"labels\") 或 upsert_label 获取）"),
				"removeLabelIds": strArrProp("可选，要移除的标签 ID 数组"),
				"snoozeUntilMs":  intRangeProp(0, 253402300799999, "可选，推迟到未来 Unix 毫秒时间戳再提醒；传 0 表示取消推迟"),
			}, "mailIds"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "set_reply_reminder",
			Description: "为单封已收原信设置 1 至 365 天后的未回复跟进提醒，或传 days=0 取消提醒。已回复、草稿、已发或垃圾/回收站邮件不可设置。自动按 mailId 校验邮箱归属。",
			InputSchema: objSchema(map[string]any{
				"mailId": strProp("必填，原邮件 ID（由 search_messages、search_mailbox 或 get_workspace_context 返回；Omni 智能体也可传本次资料编号 S1、M1）"),
				"days":   intRangeProp(0, 365, "必填，提醒天数：1 至 365 表示若干天后提醒，0 表示取消已有提醒"),
			}, "mailId", "days"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "upsert_inbox_rule",
			Description: "新建或更新收件箱自动分类规则（工作空间级权限，后台自动化不可调用）。强烈建议先传 dryRun=true 预览历史收件箱命中数与最多 5 封样例，用户确认后再 dryRun=false 保存。不提供永久删除动作。",
			InputSchema: objSchema(map[string]any{
				"id":           strProp("可选，更新已有规则时传原规则 ID（来自 read_business_data(resource=\"rules\")）；留空为新建"),
				"name":         map[string]any{"type": "string", "minLength": 1, "maxLength": 120, "description": "必填，规则名称（1 至 120 字符）"},
				"enabled":      boolProp("可选，是否启用该规则，默认 true"),
				"priority":     intRangeProp(0, 100000, "可选，优先级数字，越小越先匹配；留空自动追加末尾"),
				"matchMode":    enumProp([]string{"AND", "OR"}, "条件组合方式，默认 AND（全部满足），OR 为满足任一"),
				"accountScope": strProp("可选，作用范围：\"all\"（默认全部邮箱）或由 list_accounts 返回的单个常规邮箱 ID"),
				"conditions":   ruleConditionsSchema(ruleFields, ruleOperators),
				"actions": map[string]any{
					"type": "array", "minItems": 1, "maxItems": 16,
					"description": "必填，命中后执行的动作数组（至少 1 项）",
					"items": objSchema(map[string]any{
						"type":   enumProp(ruleActionTypes, "必填，动作类型：move(移动)/archive(归档)/mark_read(标已读)/star(标星)/add_label(加标签)/trash(移入回收站)/mark_spam(标垃圾)/record(仅记录命中)"),
						"target": strProp("move 时必填目标文件夹（inbox/archive/trash/spam 或 imap:...）；add_label 时必填真实标签 ID；其余动作留空"),
					}, "type"),
				},
				"stopMatching": boolProp("可选，命中后是否停止继续匹配后续低优先级规则，默认 false"),
				"dryRun":       boolProp("可选，true 仅预览命中数与最多 5 封样例不保存，false（默认）直接保存"),
			}, "name", "conditions", "actions"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "upsert_label",
			Description: "新建或更新工作空间邮件标签的名称与颜色（工作空间级权限，后台自动化不可调用）。返回 label.id 可用于 update_messages 与 upsert_inbox_rule。",
			InputSchema: objSchema(map[string]any{
				"id":    strProp("可选，修改已有标签时传原标签 ID；留空为新建"),
				"name":  map[string]any{"type": "string", "minLength": 1, "maxLength": 30, "description": "必填，标签名称（1 至 30 字符）"},
				"color": strProp("可选，6 位十六进制颜色，例如 #2563EB（留空默认 #2563EB）"),
			}, "name"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "upsert_contact",
			Description: "新建或更新工作空间联系人信息（姓名、公司、职务、电话、备注、分组、VIP；不提供删除联系人或修改黑名单，后台自动化不可调用）。按 id 或已有主邮箱自动更新。",
			InputSchema: objSchema(map[string]any{
				"id":              strProp("可选，更新已有联系人时传原 ID（来自 search_contacts）"),
				"name":            strProp("联系人姓名（留空时自动取邮箱前缀）"),
				"email":           strProp("必填，联系人主邮箱地址，须为有效邮箱格式"),
				"company":         strProp("可选，公司或组织名称"),
				"title":           strProp("可选，职位或头衔"),
				"phone":           strProp("可选，联系电话"),
				"note":            strProp("可选，备注说明（最多 2000 字符）"),
				"sourceAccountId": strProp("可选，来源邮箱 ID（由 list_accounts 返回）"),
				"groups":          strArrProp("可选，所属联系人分组名称数组"),
				"vip":             boolProp("可选，是否设为 VIP 联系人"),
			}, "email"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "configure_auto_reply",
			Description: "配置工作空间休假/外出自动回复（局部更新，至少传一个字段；内置 RFC3834 防循环保护，后台自动化不可调用）。开启（enabled=true）时必须已有或同时提供非空 body。",
			InputSchema: objSchema(map[string]any{
				"enabled":                   boolProp("可选，是否开启休假自动回复"),
				"accountId":                 strProp("可选，生效邮箱：\"all\" 表示全部邮箱，或传 list_accounts 返回的单个常规邮箱 ID"),
				"startTime":                 strProp("可选，生效开始时间，格式 YYYY-MM-DD 或 RFC3339"),
				"endTime":                   strProp("可选，生效结束时间，格式 YYYY-MM-DD 或 RFC3339（不得早于 startTime）"),
				"contactsAndSameDomainOnly": boolProp("可选，是否仅自动回复通讯录联系人与同域名发件人"),
				"limitOncePer4Days":         boolProp("可选，是否每 4 天对同一发件人最多自动回复一次"),
				"subject":                   strProp("可选，自动回复主题（留空默认加“[自动回复] ”前缀）"),
				"body":                      strProp("可选，自动回复正文内容（开启时不能为空）"),
			}),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "configure_smart_filing",
			Description: "配置指定 IMAP 邮箱的按文件夹名称智能归类开关，或传 previewOnly=true 仅预览匹配样例（后台自动化不可调用）。开启前邮箱须至少存在一个可选 IMAP 云端文件夹。",
			InputSchema: objSchema(map[string]any{
				"accountId":   strProp("必填，IMAP 协议邮箱 ID（由 list_accounts 返回）"),
				"incoming":    boolProp("可选，是否开启“收到的邮件”智能归类"),
				"outgoing":    boolProp("可选，是否开启“已发送的邮件”智能归类"),
				"previewOnly": boolProp("可选，true 仅预览最近收发邮件的归类命中样例而不改动开关"),
			}, "accountId"),
			Annotations: localActionToolAnnotations(true),
		},
		{
			Name:        "update_business_preferences",
			Description: "修改工作台非安全类重要业务偏好（严格白名单，至少传一项，后台自动化不可调用）。严禁且不支持修改 PIN、MCP 端口、代理、API 密钥、隐私/钓鱼/外链图片开关或资料库路径；修改前可先调用 read_business_data(resource=\"preferences\") 查看当前值。",
			InputSchema: objSchema(map[string]any{
				"defaultSendAccountId":       strProp("可选，默认发件邮箱 ID（由 list_accounts 返回，传空字符串清除默认）"),
				"lockReplyToOriginalAccount": boolProp("可选，回复/转发是否默认锁定原收件邮箱"),
				"undoSendSeconds":            intEnumProp([]int{5, 10, 20}, "可选，发件可撤销缓冲秒数：5、10 或 20"),
				"autoAppendSignature":        boolProp("可选，写信时是否自动附加邮箱签名"),
				"syncIntervalMinutes":        intRangeProp(1, 120, "可选，后台定时同步间隔（1 至 120 分钟）"),
				"offlineRetentionDays":       intEnumProp([]int{0, 30, 90, 180, 365}, "可选，离线保留邮件窗口：0（全部历史）、30、90、180 或 365 天"),
				"imapIdle":                   boolProp("可选，是否启用 IMAP IDLE 实时推送"),
				"calendarReminders":          boolProp("可选，是否开启日程桌面提醒"),
				"calendarCountdown":          boolProp("可选，是否显示日程倒计时"),
				"showDesktopNotifications":   boolProp("可选，是否显示系统桌面通知"),
				"threadOrder":                enumProp([]string{config.ThreadNewestFirst, config.ThreadOldestFirst}, "可选，同一会话邮件顺序：desc（最新在前）或 asc（最早在前）"),
				"composeDisplayMode":         enumProp([]string{config.ComposeDisplayPane, config.ComposeDisplayPopup}, "可选，写信方式：pane（阅读区展开）或 popup（独立窗口）"),
				"spamTrashPosition":          enumProp([]string{config.SpamTrashAfterArchive, config.SpamTrashAtBottom}, "可选，垃圾邮件与回收站位置：archive（归档下方）或 bottom（侧边栏底部）"),
				"mailListStyle":              enumProp([]string{config.MailListStyleCard, config.MailListStyleDivider}, "可选，邮件列表样式：card（卡片）或 divider（分隔线）"),
				"aiPersonalMemory":           map[string]any{"type": "string", "maxLength": 2000, "description": "可选，Omni AI 工作空间个性化背景与表达偏好（最多 2000 字符，传空字符串清空）"},
				"omniMemory":                 boolProp("可选，是否开启 Omni AI 单封邮件问答记忆"),
				"aiAutoSummarizeOnOpen":      boolProp("可选，展开摘要栏后打开邮件时是否自动摘要"),
			}),
			Annotations: localActionToolAnnotations(true),
		},
	}
}

// 与桌面端条件树共用四层子组上限。展开有限层数，便于仅支持内联参数的客户端读取。
func ruleConditionsSchema(fields, operators []string) map[string]any {
	leaf := objSchema(map[string]any{
		"field":    enumProp(fields, "匹配字段"),
		"operator": enumProp(operators, "文本默认 contains，布尔用 equals 或 not_equals"),
		"value":    strProp("匹配值，布尔用 true 或 false 字符串，多值用逗号分隔"),
		"negate":   boolProp("条件取反"),
	}, "field", "value")
	node := leaf
	for range 4 {
		group := objSchema(map[string]any{
			"mode":     enumProp([]string{"AND", "OR"}, "全部满足或满足任一"),
			"children": map[string]any{"type": "array", "minItems": 1, "maxItems": 64, "items": node},
			"negate":   boolProp("整组取反"),
		}, "mode", "children")
		node = map[string]any{"anyOf": []map[string]any{leaf, group}}
	}
	return map[string]any{
		"type": "array", "minItems": 1, "maxItems": 64, "items": node,
		"description": "条件或子组共 1 至 64 项。用 mode 和 children 嵌套最多 4 层，negate 可取反。",
	}
}
