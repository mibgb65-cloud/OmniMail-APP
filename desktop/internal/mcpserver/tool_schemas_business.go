package mcpserver

func buildBusinessToolCatalog(client ClientKeyDTO) []mcpToolSchema {
	page := map[string]any{
		"cursor":   strProp("可选，上一页返回的 nextCursor；翻页时须保留原筛选条件"),
		"pageSize": intRangeProp(1, 100, "可选，每页数量（1 至 100，默认 50）"),
	}
	allowedResources := allowedBusinessResourceNames(client)
	resourceProp := strProp("必填，业务资源名（先调 list_business_resources 获取）")
	if len(allowedResources) > 0 {
		resourceProp = enumProp(allowedResources, "必填，当前连接已授权读取的精确业务资源名，切勿自行编造")
	}
	return append([]mcpToolSchema{
		{
			Name:        "get_message",
			Description: "读取单封邮件的完整详情（正文、原始邮件头、收发/抄送/密送、标签、会议邀请、安全检测及全部附件/内嵌图 attachmentId）。内置会话专用；正文过长时按 nextOffset 续读。",
			InputSchema: objSchema(map[string]any{
				"mailId": strProp("必填，邮件 ID；Omni 智能体也可直接传本次资料编号 S1、M1。由 search_messages、search_mailbox 或 get_workspace_context 返回"),
				"format": enumProp([]string{"text", "html"}, "可选，text 返回纯文本（默认），html 返回安全过滤后的 HTML"),
				"offset": intRangeProp(0, 10000000, "可选，正文起始字符位置，默认 0"),
				"limit":  intRangeProp(1, 32000, "可选，本次读取字符数，默认 16000，上限 32000"),
			}, "mailId"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "list_attachments",
			Description: "按邮件 ID、邮箱 ID 或文件名关键词分页查找附件与内嵌图片（需同时具备 read_attachments 与 read_body）。返回 id 可直接传给 read_attachment 自动下载解析。",
			InputSchema: objSchema(map[string]any{
				"mailId":    strProp("可选，限定单封邮件 ID"),
				"accountId": strProp("可选，限定邮箱 ID（由 list_accounts 返回）"),
				"query":     strProp("可选，文件名模糊匹配关键词"),
				"cursor":    page["cursor"],
				"pageSize":  page["pageSize"],
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "read_attachment",
			Description: "自动下载并读取邮件附件或内嵌图片（支持 Word/Excel/PDF/PPTX/文本/图片），无需用户手动上传。长文须按返回的 nextOffset 与 contentSha256（作为 version）续读至 hasMore=false；图片可配合 imageRegion 裁剪放大。",
			InputSchema: objSchema(materialSchema("attachmentId", "必填，由 get_thread / get_message / list_attachments 返回的附件 ID"), "attachmentId"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "list_knowledge_files",
			Description: "按文件夹分页浏览当前工作空间绑定的只读资料库目录，返回相对路径 path 供 read_knowledge_file 读取（需授权全部常规邮箱）。",
			InputSchema: objSchema(map[string]any{
				"directory": strProp("可选，资料库内相对目录路径，留空或传 . 表示根目录，严禁传绝对路径或 .."),
				"query":     strProp("可选，当前目录内按文件名模糊筛选"),
				"cursor":    page["cursor"],
				"pageSize":  page["pageSize"],
			}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "read_knowledge_file",
			Description: "只读解析资料库内的文档或图片（Word/Excel/PDF/PPTX/文本/图片）。path 必须来自 list_knowledge_files，长文档按 nextOffset 与 version(contentSha256) 续读至 hasMore=false。",
			InputSchema: objSchema(materialSchema("path", "必填，由 list_knowledge_files 返回的资料库相对文件路径"), "path"),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "list_business_resources",
			Description: "列出当前连接实际可读取的业务资源目录及其 supportsSearch、supportsAccount 能力标志。调用 read_business_data 前应先调用此工具确认参数支持情况。",
			InputSchema: objSchema(map[string]any{}),
			Annotations: readOnlyToolAnnotations(),
		},
		{
			Name:        "read_business_data",
			Description: "按精确资源名分页读取工作空间结构化业务资料（账号、文件夹、IMAP 目录树、联系人、企业通讯录、日历、待办、未回复提醒、智能归类、规则、标签、自动化任务及运行记录、工作台业务偏好等）。仅当 list_business_resources 标注 supportsAccount/supportsSearch 为 true 时才可传 accountId/query。",
			InputSchema: objSchema(map[string]any{
				"resource":  resourceProp,
				"accountId": strProp("可选，仅 supportsAccount=true 的资源可传（由 list_accounts 返回的邮箱 ID）；工作空间级资源传此参数会报错"),
				"id":        strProp("可选，按单条记录 ID 精确筛选"),
				"query":     strProp("可选，仅 supportsSearch=true 的资源可传模糊关键词；不支持搜索的资源传此参数会报错"),
				"cursor":    page["cursor"],
				"pageSize":  page["pageSize"],
			}, "resource"),
			Annotations: readOnlyToolAnnotations(),
		},
	}, buildWorkspaceReadCatalog()...)
}

func materialSchema(id, description string) map[string]any {
	return map[string]any{
		id:       strProp(description),
		"offset": intRangeProp(0, 100000000, "可选，起始偏移量，首次为 0，续读传上次返回的 nextOffset（text 按字符计，file 按字节计）"),
		"limit":  intRangeProp(1, 32000, "可选，单次读取量，text 默认 16000（上限 32000 字符）；file 按字节计"),
		"mode":   enumProp([]string{"auto", "text", "image", "file"}, "可选读取模式，默认 auto（文档抽文本、图片返回视觉块）；file 返回原文件 Base64 分片"),
		"imageRegion": objSchema(map[string]any{
			"x":      intRangeProp(0, 100000, "裁剪左上角 X 像素坐标"),
			"y":      intRangeProp(0, 100000, "裁剪左上角 Y 像素坐标"),
			"width":  intRangeProp(1, 100000, "裁剪宽度像素"),
			"height": intRangeProp(1, 100000, "裁剪高度像素"),
		}, "x", "y", "width", "height"),
		"version": strProp("续读时必填，传首次返回的 contentSha256，防止文件变更导致分片错接"),
	}
}
