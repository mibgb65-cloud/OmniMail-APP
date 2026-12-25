package automation

import "slices"

type eventType struct{ group, label string }

var eventTypes = map[string]eventType{
	"received":          {"mail", "收到新邮件"},
	"rule_hit":          {"mail", "命中收件规则"},
	"matched":           {"mail", "首次满足一组条件"},
	"folder_enter":      {"mail", "进入文件夹"},
	"folder_leave":      {"mail", "移出文件夹"},
	"label_add":         {"mail", "添加标签"},
	"label_remove":      {"mail", "移除标签"},
	"star":              {"mail", "标记星标"},
	"unstar":            {"mail", "取消星标"},
	"read":              {"mail", "标为已读"},
	"unread":            {"mail", "标为未读"},
	"archive":           {"mail", "邮件已归档"},
	"snooze_due":        {"mail", "稍后处理到期"},
	"first_sender":      {"mail", "首次收到此人来信"},
	"automated":         {"mail", "收到系统通知"},
	"draft_created":     {"send", "新建草稿"},
	"before_send":       {"send", "发送前检查"},
	"scheduled":         {"send", "加入定时发送"},
	"sent":              {"send", "邮件发送成功"},
	"replied":           {"send", "我已回复"},
	"send_failed":       {"send", "发送最终失败"},
	"bounce":            {"send", "收到退信"},
	"draft_idle":        {"send", "草稿长时间未发送"},
	"reply_received":    {"follow", "对方回复了我"},
	"await_reply":       {"follow", "发出后对方未回复"},
	"await_me":          {"follow", "收到后我未回复"},
	"still_unread":      {"follow", "持续未读"},
	"reminder_due":      {"follow", "待回复提醒到期"},
	"thread_return":     {"follow", "沉寂的会话再次活跃"},
	"thread_burst":      {"follow", "会话短时间内多次来信"},
	"repeated_sender":   {"follow", "同一联系人连续来信未回复"},
	"participant_added": {"follow", "会话出现新参与人"},
	"attachment":        {"file", "收到附件"},
	"downloaded":        {"file", "附件下载完成"},
	"similar_file":      {"file", "收到同名或同类型附件"},
	"many_files":        {"file", "收到多个附件"},
	"library_changed":   {"file", "资料库文件变化"},
	"invite":            {"calendar", "收到会议邀请"},
	"conflict":          {"calendar", "会议时间冲突"},
	"meeting_changed":   {"calendar", "会议改期或更新"},
	"meeting_cancelled": {"calendar", "会议取消"},
	"rsvp":              {"calendar", "参会状态变化"},
	"meeting_before":    {"calendar", "会议开始前"},
	"meeting_end":       {"calendar", "会议结束后"},
	"todo_created":      {"calendar", "新建待办"},
	"todo_due":          {"calendar", "待办即将到期"},
	"todo_overdue":      {"calendar", "待办逾期"},
	"todo_completed":    {"calendar", "待办完成"},
	"todo_reopened":     {"calendar", "待办重新打开"},
	"contact_created":   {"contacts", "新增联系人"},
	"group_join":        {"contacts", "加入联系人分组"},
	"group_leave":       {"contacts", "移出联系人分组"},
	"vip":               {"contacts", "设为 VIP"},
	"contact_changed":   {"contacts", "联系人资料更新"},
	"first_domain":      {"contacts", "首次与该域名往来"},
	"contact_idle":      {"contacts", "长期未联系"},
	"contact_return":    {"contacts", "久未联系的客户再次来信"},
	"schedule":          {"time", "按时间"},
	"threshold":         {"time", "匹配邮件达到指定数量"},
	"manual":            {"other", "对所选邮件手动运行"},
	"task_completed":    {"other", "其他任务完成"},
	"task_failed":       {"other", "其他任务失败"},
	"task_waiting":      {"other", "其他任务等待确认"},
	"approval_approved": {"other", "发送审批通过"},
	"approval_rejected": {"other", "发送审批被拒绝"},
	"approval_expired":  {"other", "发送审批超时"},
	"sync_error":        {"other", "连续同步失败"},
	"sync_recovered":    {"other", "同步已恢复"},
	"unlocked":          {"other", "工作空间解锁"},
	"external":          {"other", "授权的 MCP 客户端请求运行"},
}

func oneOf(s string, values ...string) bool { return slices.Contains(values, s) }

func (w *Workflow) messageEvent() bool {
	switch eventTypes[w.Event].group {
	case "mail", "follow", "file", "send":
		return !oneOf(w.Event, "library_changed", "draft_created", "draft_idle", "before_send")
	default:
		return oneOf(w.Event, "manual", "external", "first_domain", "contact_return", "invite", "conflict", "threshold") || w.Event == "schedule" && w.FilterMail
	}
}

func (w *Workflow) timed() bool {
	return oneOf(w.Event, "await_me", "await_reply", "still_unread", "draft_idle", "thread_return", "thread_burst", "repeated_sender", "contact_return", "contact_idle", "meeting_before", "todo_due")
}

func (w *Workflow) needsTarget() bool {
	return oneOf(w.Event, "rule_hit", "folder_enter", "folder_leave", "label_add", "label_remove", "group_join", "group_leave", "task_completed", "task_failed", "task_waiting", "external")
}

func (w *Workflow) nativeMail() bool {
	return w.messageEvent() && !oneOf(w.Event, "scheduled", "send_failed")
}
