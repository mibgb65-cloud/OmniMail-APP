package omniagent

import (
	"fmt"
	"net/url"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

func (r *Run) allows(name string) bool {
	if name == "read_selected_mail" || name == "request_input" {
		return true
	}
	if r.followupReadOnly() {
		return name == "search_messages" || name == "get_thread"
	}
	if name == "run_command" {
		return r.AdvancedPermissions && r.Skill == ""
	}
	if r.Background {
		return name == "reply_preview"
	}
	switch r.Skill {
	case "triage":
		return false
	case "schedule":
		return name == "find_free_slots" || name == "reply_preview" || name == "calendar_preview"
	case "reply-with-library", "batch-draft":
		return name == "reply_preview"
	case "":
		return true
	}
	return false
}

// 技能的前置条件由程序核对。只允许使用本次实际读取的资料和对应邮箱的忙闲。
func (r *Run) skillEvidence(account string) bool {
	switch r.Skill {
	case "schedule":
		for _, result := range r.Calendars {
			if result.Source.Account == account {
				return true
			}
		}
		return false
	case "reply-with-library":
		for _, source := range r.Progress.Sources {
			if source.Kind == "knowledge" && source.Read {
				return true
			}
		}
		return false
	}
	return true
}

func (r *Run) goal() string {
	switch r.Skill {
	case "triage":
		return "按紧急程度整理本次选择的邮件，列出依据、待办和截止时间。只给出建议。"
	case "schedule":
		return "核对邮件中最后确认的日期、时区和时长。信息冲突时先追问。用本机忙闲工具核对时间后再建议空档，引用 [C1] 等结果编号。"
	case "reply-with-library":
		return "先阅读已选邮件和资料库文件，逐项核对后生成回复预览，指出文件依据。缺少文件时请用户选择资料。"
	case "batch-draft":
		return "为每封已选邮件分别读取原文并生成独立回复预览，逐封列出成功和待处理项。"
	}
	return ""
}

func modelLabel(cfg ai.ProviderConfig) string {
	label := cfg.Provider + " · " + cfg.Model
	if endpoint, err := url.Parse(cfg.BaseURL); err == nil && endpoint.Host != "" {
		label += " · " + endpoint.Host
	}
	return label
}

func (r *Run) outboundDetail(s config.AppSettings, cfg ai.ProviderConfig) string {
	if r.Semantic != "" {
		return modelLabel(cfg) + "\n将提供语义筛选条件和按共享设置提取的邮件节选。"
	}
	fields := []string{"本次要求"}
	if r.ReviewAnswer {
		fields = append(fields, "已核对的资料，用于复核读信答复")
	}
	if r.Followup != nil {
		fields = append(fields, "最近讨论同一邮件的用户要求和编号，原信内容按需重新读取")
	}
	if len(r.Sources) > 0 {
		fields = append(fields, "所选资料的编号和类型")
	}
	if s.OmniMemory && (!r.Prepared && !r.Private || r.Progress.MemoryCount > 0) {
		fields = append(fields, "本会话可用的历史")
	}
	if s.AiPersonalMemory != "" {
		fields = append(fields, "个人偏好")
	}
	mail := false
	seen := map[string]bool{}
	for _, source := range r.Progress.Sources {
		if source.Kind == "mail" && source.Read && r.subjectsOnly(source.Ref) {
			if !seen["subjects"] {
				fields = append(fields, "邮件主题清单及编号")
				seen["subjects"] = true
			}
			continue
		}
		if seen[source.Kind] || (!source.Read && !(r.Progress.Mode == "text" && (source.Kind == "mail" || source.Kind == "calendar" || source.Kind == "upload"))) {
			continue
		}
		seen[source.Kind] = true
		switch source.Kind {
		case "mail":
			mail = true
			fields = append(fields, "邮件正文节选")
		case "availability", "calendar":
			fields = append(fields, "日程时段")
		case "attachment", "knowledge":
			fields = append(fields, "文件文字节选")
		case "upload":
			fields = append(fields, "上传文件的文字或图片")
		case "contact":
			fields = append(fields, "联系人姓名、公司及分组")
		case "draft":
			fields = append(fields, "草稿正文节选")
		}
	}
	if mail {
		for _, field := range []struct {
			on   bool
			name string
		}{
			{s.AiIncludeSenderAndAttachments, "主题"}, {s.AiIncludeSentAt, "发送时间"}, {s.AiIncludePriority, "优先级"},
			{s.AiIncludeSenderName, "发件人姓名"}, {s.AiIncludeRecipientNames, "收件人姓名"}, {s.AiIncludeCcNames, "抄送人姓名"}, {r.History, "附上的问答"},
		} {
			if field.on {
				fields = append(fields, field.name)
			}
		}
	}
	if len(r.Rounds) > 0 {
		fields = append(fields, "本次工具交互和补充信息")
	}
	return fmt.Sprintf("%s\n将提供%s。", modelLabel(cfg), strings.Join(fields, "、"))
}
