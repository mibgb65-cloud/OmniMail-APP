package omniagent

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"omnimail/internal/agentharness"
)

var ErrWriteUncertain = errors.New("写入结果需要在工作空间核实")

const restoreFailed = "已撤销发送，草稿恢复失败，请重试撤销以恢复草稿"

func (r *Run) workspaceReceipt(name, data string) string {
	var flags struct {
		DryRun, PreviewOnly, Navigated bool
		MailID                         string
	}
	_ = json.Unmarshal([]byte(data), &flags)
	if name == "ui_navigate" && flags.Navigated && flags.MailID != "" {
		r.recordOpenedMail(flags.MailID)
		return "已打开指定邮件"
	}
	if flags.DryRun || flags.PreviewOnly {
		return "已生成操作预览"
	}
	if label, ok := writeReceipts[name]; ok {
		return label
	}
	return "操作已完成"
}

var writeReceipts = map[string]string{
	"create_draft": "已保存草稿", "update_draft": "已更新草稿", "delete_draft": "已删除草稿", "open_draft_in_app": "已打开草稿",
	"send_draft": "邮件已加入发件箱，可在发件箱查看投递进度", "cancel_outbox_job": "已撤销发送任务",
	"upsert_calendar_event": "已保存日程", "set_calendar_completed": "已更新待办状态", "update_messages": "已更新邮件", "set_reply_reminder": "已更新回复提醒",
	"upsert_inbox_rule": "已保存收件规则", "upsert_label": "已保存标签", "upsert_contact": "已保存联系人", "configure_auto_reply": "已更新自动回复",
	"configure_smart_filing": "已更新智能归类", "update_business_preferences": "已更新业务偏好", "propose_automation": "已提交自动化预览，等待用户确认",
	"ui_navigate": "已切换视图", "ui_open_compose_prefill": "已打开写信窗口", "ui_highlight_messages": "已标出邮件",
}

func sendFailure(reason string) string {
	if reason == "" || strings.HasPrefix(reason, "工作空间操作未完成") {
		return "邮件未加入发件箱，请核对草稿和发件设置"
	}
	return "邮件未加入发件箱。" + strings.TrimSuffix(reason, "。")
}

// 投递及执行失败时只展示本地回执，避免模型将尝试过的操作写成已完成。
func (r *Run) requiresWriteReceipt() bool {
	return slices.ContainsFunc(r.Traces, func(trace agentharness.ToolTraceItem) bool {
		_, write := writeReceipts[trace.ToolName]
		return trace.ToolName == "send_draft" || write && (trace.Status == "error" || trace.Summary == "已跳过")
	})
}

func (r *Run) writeSummary() string {
	var done []string
	for _, trace := range r.Traces {
		receipt, ok := writeReceipts[trace.ToolName]
		if !ok {
			continue
		}
		switch {
		case trace.Status == "allowed", trace.Status == "error" && (trace.ToolName == "send_draft" || trace.Summary == restoreFailed):
			done = append(done, trace.Summary)
		case trace.ToolName == "send_draft" && trace.Status == "denied" && trace.Summary == "已跳过":
			done = append(done, "已跳过发送")
		case trace.ToolName == "ui_navigate" && trace.Status == "error":
			done = append(done, "未能确认跳转，请核对目标是否仍可访问")
		case trace.Status == "error":
			done = append(done, "未能"+strings.TrimPrefix(receipt, "已"))
		case trace.Status == "denied" && trace.Summary == "已跳过":
			done = append(done, "已跳过"+strings.TrimPrefix(receipt, "已"))
		}
	}
	if r.PendingWrite != "" {
		done = append(done, ErrWriteUncertain.Error())
	}
	if len(done) == 0 {
		return ""
	}
	return strings.Join(done, "。\n") + "。"
}

func (r *Run) withReceipts(message string) string {
	if done := r.writeSummary(); done != "" {
		return done + "\n" + message
	}
	return message
}
