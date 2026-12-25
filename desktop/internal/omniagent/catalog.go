package omniagent

import (
	"maps"
	"slices"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"

	"omnimail/internal/ai"
	"omnimail/internal/automation"
)

type reference struct {
	Ref string `json:"ref" jsonschema_description:"已选资料编号，例如 M1"`
}

type readInput struct {
	reference
	Offset int `json:"offset" jsonschema:"minimum=0,maximum=64000"`
}

type promptInput struct {
	Question string `json:"question"`
}

type replyInput struct {
	Ref  string `json:"ref" jsonschema_description:"已核对的邮件或草稿编号，例如已选的 M1 或检索结果 S1"`
	Body string `json:"body"`
}

type taskInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Start string `json:"start" jsonschema:"format=date-time"`
}

type calendarInput struct {
	reference
	taskInput
	End string `json:"end" jsonschema:"format=date-time"`
}

type slotsInput struct {
	reference
	Start     string `json:"start" jsonschema:"format=date-time"`
	End       string `json:"end" jsonschema:"format=date-time"`
	Requested string `json:"requested" jsonschema:"format=date-time"`
	Minutes   int    `json:"minutes" jsonschema:"minimum=5,maximum=480"`
}

type searchInput struct {
	Query string `json:"query" jsonschema_description:"按发件人姓名、地址、主题和正文匹配。用空格分隔关键词，如 人名 食堂。每个词可分别出现在不同字段。"`
	Ref   string `json:"ref,omitempty" jsonschema_description:"已选资料编号，如 M1。涉及多个邮箱时必填。"`
	Days  *int   `json:"days,omitempty" jsonschema:"minimum=1,maximum=31" jsonschema_description:"近几天，默认 30。与 start、end 二选一。"`
	Start string `json:"start,omitempty" jsonschema:"format=date-time"`
	End   string `json:"end,omitempty" jsonschema:"format=date-time"`
}

// 声明与输入校验共用 Eino 从类型推导的字段和必填项。
func describe[T any](name, description string) *schema.ToolInfo {
	info, err := utils.GoStruct2ToolInfo[T](name, description)
	if err != nil {
		panic(err)
	}
	return info
}

var definitions = []toolDefinition{
	{describe[promptInput]("request_input", "向用户询问任务缺少的信息，例如时区或会议时长。"), invocation.input},
	{describe[readInput]("read_selected_mail", "读取已选邮件、草稿、日程或文件的文字。offset 从 0 开始。"), invocation.readSelected},
	{describe[automation.Inquiry]("read_automations", automation.ReadHelp), invocation.readAutomations},
	{describe[automation.Change]("configure_automation", automation.ChangeHelp), invocation.configureAutomation},
	{describe[taskInput]("automation_preview", "预览一次性任务。start 为带时区的未来 RFC3339 时间，title 是任务名，body 是任务要求。用户确认并启用后生效。"), invocation.preview},
	{describe[calendarInput]("calendar_preview", "预览本地日程。ref 指定所属邮箱，title 是日程名，body 是备注，start 和 end 为带时区的 RFC3339 时间。用户确认后添加。"), invocation.preview},
	{describe[slotsInput]("find_free_slots", "申请查询 ref 对应邮箱日程。start、end、requested 为含时区的 RFC3339 时间，分别是查询起止及拟约时间，minutes 为会议分钟数。"), invocation.findSlots},
	{describe[searchInput]("search_messages", "按关键词搜索本机邮件（有已选邮箱时默认在该邮箱内搜索），按收信时间从新到旧返回。查最新消息只需 query。可传 days 或一对 RFC3339 起止时间，最多 31 天。"), invocation.searchMail},
	{describe[reference]("get_thread", "申请查看该邮件的同一往来中较近的邮件正文。"), invocation.searchMail},
	{describe[replyInput]("reply_preview", "为邮件或草稿生成一份正文预览，用户可在本机编辑、保存或申请发送。"), invocation.reply},
}

func (r *Run) available(name string) bool {
	if !r.allows(name) {
		return false
	}
	switch name {
	case "request_input", "automation_preview", "read_automations", "configure_automation":
		return true
	case "search_messages", "reply_preview":
		if r.workspaceTools != nil {
			return true
		}
	case "read_selected_mail":
		return len(r.Sources) > 0
	}
	for _, s := range r.Sources {
		switch name {
		case "get_thread", "reply_preview":
			if s.Kind == "mail" || name == "reply_preview" && s.Kind == "draft" {
				return true
			}
		case "search_messages", "find_free_slots", "calendar_preview":
			if s.Account != "" {
				return true
			}
		}
	}
	return false
}

func (e *execution) tools() []tool.BaseTool {
	var tools []tool.BaseTool
	for _, def := range definitions {
		if e.run.available(def.Name) {
			tools = append(tools, &mailTool{e, def})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(e.run.workspaceTools)) {
		info := e.run.workspaceTools[name].info
		tools = append(tools, &mailTool{e, toolDefinition{ToolInfo: info}})
	}
	return tools
}

func providerTools(infos []*schema.ToolInfo) ([]ai.AgentTool, error) {
	result := make([]ai.AgentTool, 0, len(infos))
	for _, info := range infos {
		params, err := info.ToJSONSchema()
		if err != nil {
			return nil, err
		}
		result = append(result, ai.AgentTool{Name: info.Name, Description: info.Desc, Parameters: params})
	}
	return result, nil
}
