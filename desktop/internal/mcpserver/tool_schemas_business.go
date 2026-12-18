package mcpserver

func buildBusinessToolCatalog() []mcpToolSchema {
	page := map[string]any{"cursor": strProp("上页返回的游标，保留其他筛选条件"), "pageSize": intProp("单页数量 1~100，可续读全部结果")}
	return append([]mcpToolSchema{
		{Name: "get_message", Description: "读取单封邮件的完整资料，包括正文、邮件头、收发件人、标签、会议邀请及全部附件和内联图片 ID。正文支持按 Unicode 字符续读。", InputSchema: objSchema(map[string]any{"mailId": strProp("邮件 ID"), "format": map[string]any{"type": "string", "enum": []string{"text", "html"}, "description": "默认纯文本，html 返回净化 HTML 源码"}, "offset": intProp("正文起始字符位置，默认 0"), "limit": intProp("本次正文字符数，默认 16000，最多 32000")}, "mailId"), Annotations: readOnlyToolAnnotations()},
		{Name: "list_attachments", Description: "按邮件、账号或文件名检索全部附件和内联图片，可翻页。附件尚未缓存时仍可直接用 read_attachment 自动下载读取。", InputSchema: objSchema(map[string]any{"mailId": strProp("可选邮件 ID"), "accountId": strProp("可选邮箱账号"), "query": strProp("可选文件名关键词"), "cursor": page["cursor"], "pageSize": page["pageSize"]}), Annotations: readOnlyToolAnnotations()},
		{Name: "read_attachment", Description: "直接读取邮件附件或内联图片。自动下载并解析 Word、Excel、PDF、演示文稿、文本等，图片返回可视内容。长文按 nextOffset 续读至 hasMore=false，再做完整分析，无需让用户上传。可返回原文件。", InputSchema: objSchema(materialSchema("attachmentId", "附件 ID，由 get_thread/get_message/list_attachments 返回"), "attachmentId"), Annotations: readOnlyToolAnnotations()},
		{Name: "list_knowledge_files", Description: "列出当前绑定知识库的全部文件与子目录，按目录翻页，不限制文件格式。返回相对路径供 read_knowledge_file 读取。", InputSchema: objSchema(map[string]any{"directory": strProp("相对目录，默认根目录"), "query": strProp("当前目录内按文件名筛选"), "cursor": page["cursor"], "pageSize": page["pageSize"]}), Annotations: readOnlyToolAnnotations()},
		{Name: "read_knowledge_file", Description: "直接读取绑定知识库内的文档和图片，支持 Word、Excel、PDF 等格式和字符续读。", InputSchema: objSchema(materialSchema("path", "知识库内文件相对路径"), "path"), Annotations: readOnlyToolAnnotations()},
		{Name: "list_business_resources", Description: "列出可读取的完整业务资料目录及查询方式，覆盖账号、邮件、联系人、日历、待办、草稿、发件队列、规则、标签、同步、已保存 AI 资料与接入邮箱。", InputSchema: objSchema(map[string]any{}), Annotations: readOnlyToolAnnotations()},
		{Name: "read_business_data", Description: "按业务资源名称读取当前工作空间资料，支持关键词、账号、记录 ID 及分页。先用 list_business_resources 获取资源列表，继续传 nextCursor 可读完全部记录。", InputSchema: objSchema(map[string]any{"resource": strProp("业务资源名称，由 list_business_resources 返回"), "accountId": strProp("可选邮箱账号"), "id": strProp("可选记录 ID"), "query": strProp("可选关键词"), "cursor": page["cursor"], "pageSize": page["pageSize"]}, "resource"), Annotations: readOnlyToolAnnotations()},
	}, buildWorkspaceReadCatalog()...)
}

func materialSchema(id, description string) map[string]any {
	return map[string]any{id: strProp(description), "offset": intProp("正文起始字符位置，首次为 0，后续用 nextOffset"), "limit": intProp("单次字符数，默认 16000，最多 32000"), "mode": map[string]any{"type": "string", "enum": []string{"auto", "text", "image", "file"}, "description": "默认 auto。file 按字节返回原文件的 Base64 数据，offset 和 limit 按字节计，续读传 nextOffset 与 version"}, "imageRegion": objSchema(map[string]any{"x": intProp("裁剪左上角 X 像素"), "y": intProp("裁剪左上角 Y 像素"), "width": intProp("裁剪宽度"), "height": intProp("裁剪高度")}, "x", "y", "width", "height"), "version": strProp("续读时传上次 contentSha256，防止文件变化造成内容错接")}
}
