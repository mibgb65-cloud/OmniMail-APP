package mcpserver

import (
	"encoding/json"
	"maps"

	"omnimail/internal/omniagent"
	"omnimail/internal/search"
)

const omniTextPage = omniagent.TextPageSize
const omniMailPage = omniagent.MailSnippetPageSize
const omniThreadPage = omniagent.ThreadPageSize

func omniPaged(name string) bool {
	switch name {
	case "search_messages", "list_conversations", "search_contacts", "list_attachments", "read_business_data", "list_knowledge_files", "list_calendar_events":
		return true
	}
	return false
}

// 当前模型通道只传文字，外部 MCP 客户端可继续按原来的声明读取图片与文件。
func omniReadSchema(name string, schema map[string]any) map[string]any {
	if name == "get_thread" {
		return objSchema(map[string]any{"id": strProp("邮件 ID 或 threadId；Omni 智能体也可传本次资料编号 S1、M1"), "cursor": strProp("续读同一往来时传上页的 nextCursor"), "pageSize": intRangeProp(1, omniThreadPage, "单页最多 8 封")}, "id")
	}
	if omniPaged(name) || name == "get_conversation" {
		out := maps.Clone(schema)
		props := maps.Clone(schema["properties"].(map[string]any))
		if name == "search_messages" {
			props["keywords"] = strArrBoundsProp(1, search.MaxMailboxKeywords, "一次提交多个词、完整短语或名称，每项按字面匹配，合并去重。操作符请写在 query。")
			props["field"] = enumProp([]string{"any", "sender", "subject", "recipient"}, "keywords 的搜索字段，默认 any 匹配发件人、主题、正文或摘要。")
			props["match"] = enumProp([]string{"any", "all"}, "keywords 默认任一命中，all 要求全部命中。与其他筛选条件取交集。")
			props["sender"] = strProp("限定发件人姓名、联系人姓名或地址，支持含空格的姓名。多种名字用 keywords 和 field=sender。")
			props["subject"] = strProp("限定主题包含的完整短语。")
			props["view"] = enumProp([]string{"snippets", "subjects"}, "列出主题用 subjects，一次批量返回可共享主题，省略 pageSize。默认 snippets 返回节选。")
			props["folder"] = enumProp([]string{"inbox", "sent", "archive", "starred", "drafts", "all"}, "可选，限定在指定文件夹内。默认检索所有可共享文件夹。")
		}
		switch name {
		case "get_conversation":
			props["limit"] = intRangeProp(1, omniMailPage, "可选，默认每页 5 条")
		case "search_messages":
			props["pageSize"] = intRangeProp(1, omniMailPage, "只取少数邮件时指定。省略时节选最多 5 封，主题清单自动批量取数。")
		default:
			props["pageSize"] = intRangeProp(1, omniMailPage, "可选，默认每页 5 条。带上 nextCursor 继续查询。")
		}
		out["properties"] = props
		return out
	}
	switch name {
	case "get_message", "read_attachment", "read_knowledge_file", "read_draft_attachment", "read_linked_mailbox":
	default:
		return schema
	}
	props := maps.Clone(schema["properties"].(map[string]any))
	props["limit"] = intRangeProp(1, omniTextPage, "可选，单页最多 2500 个字符")
	if name == "get_message" {
		props["format"] = enumProp([]string{"text"}, "纯文本")
	} else {
		delete(props, "imageRegion")
		props["mode"] = enumProp([]string{"text"}, "提取文档文字")
		props["offset"] = intRangeProp(0, 100000000, "续读时传上页的 nextOffset")
	}
	out := maps.Clone(schema)
	out["properties"] = props
	return out
}

func omniReadArgs(call omniagent.WorkspaceCall) (json.RawMessage, error) {
	switch call.Name {
	case "read_attachment", "read_knowledge_file", "read_draft_attachment", "read_linked_mailbox", "get_message", "get_conversation":
	default:
		if !omniPaged(call.Name) {
			return call.Args, nil
		}
	}
	var args map[string]any
	if json.Unmarshal(call.Args, &args) != nil || args == nil {
		return nil, omniagent.ErrScope
	}
	if omniPaged(call.Name) || call.Name == "get_conversation" {
		field := "pageSize"
		if call.Name == "get_conversation" {
			field = "limit"
		}
		if args[field] == nil && !(call.Name == "search_messages" && args["view"] == "subjects") {
			args[field] = omniMailPage
		}
		return json.Marshal(args)
	}
	if call.Name == "get_message" {
		// 原始正文与共享投影有不同的偏移量，按投影分页，业务返回只取定位信息。
		args["offset"], args["limit"], args["format"] = 0, 1, "text"
		return json.Marshal(args)
	}
	if call.Name == "read_linked_mailbox" && args["resource"] != "workbuddy_attachment" {
		return call.Args, nil
	}
	if mode := args["mode"]; mode != nil && mode != "text" {
		return nil, omniagent.ErrScope
	}
	if offset, _ := args["offset"].(float64); offset > 0 && strField(args, "version") == "" {
		return nil, omniagent.ErrScope
	}
	args["mode"] = "text"
	if args["limit"] == nil {
		args["limit"] = omniTextPage
	}
	return json.Marshal(args)
}
