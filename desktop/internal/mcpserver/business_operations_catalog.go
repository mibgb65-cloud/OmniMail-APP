package mcpserver

const calendarBusinessFields = `r.uid,r.account_id AS accountId,r.message_id AS mailId,r.title,r.start_at AS startAtMs,r.end_at AS endAtMs,
 r.is_all_day AS isAllDay,r.timezone,r.organizer_name AS organizerName,r.organizer_email AS organizerEmail,
 r.location,r.meeting_link AS meetingLink,r.description,r.rsvp_status AS rsvp,r.method,r.source,r.attendees_json AS attendeesJson,
 r.sequence,r.prev_start_at AS previousStartAtMs,r.prev_end_at AS previousEndAtMs,r.completed_at AS completedAtMs,
 r.method<>'CANCEL' AND EXISTS(SELECT 1 FROM calendar_events other WHERE NOT(other.uid=r.uid AND other.account_id=r.account_id)
  AND other.method<>'CANCEL' AND other.rsvp_status IN ('accepted','tentative','organizer') AND other.is_all_day=r.is_all_day
  AND other.start_at<r.end_at AND other.end_at>r.start_at) AS conflict`

func operationBusinessSources() []businessSource {
	return []businessSource{
		{Name: "calendar", Description: "全部日历、会议邀请、取消与改期及冲突，不限定日期窗口", From: "calendar_events r", ID: "r.uid", Account: "r.account_id", Search: "r.title||' '||r.location||' '||r.description", Fields: calendarBusinessFields},
		{Name: "todos", Description: "全部未完成及已完成待办，含完成时间", From: "calendar_events r", ID: "r.uid", Account: "r.account_id", Search: "r.title||' '||r.description", Where: "r.method<>'CANCEL' AND r.rsvp_status<>'declined'", Fields: calendarBusinessFields},
		{Name: "rules", Description: "收件规则、条件、操作、顺序与命中统计", From: "inbox_rules r", ID: "r.id", Search: "r.name", Fields: `r.id,r.name,r.enabled,r.priority,r.match_mode AS matchMode,r.account_scope AS accountScope,
   r.conditions_json AS conditionsJson,r.actions_json AS actionsJson,r.stop_matching AS stopMatching,r.hits_last_7_days AS hitsLast7Days`},
		{Name: "rule_hits", Description: "自动化规则历史命中记录", From: "rule_hit_logs r JOIN messages m ON m.id=r.message_id", ID: "r.rule_id", Account: "m.account_id", Fields: "r.id,r.rule_id AS ruleId,r.message_id AS mailId,r.hit_at AS hitAt"},
		{Name: "full_sync", Description: "全部历史邮件同步状态与进度", From: "full_sync_jobs r", ID: "r.account_id", Account: "r.account_id", Fields: `r.account_id AS accountId,r.state,r.include_junk AS includeJunk,r.current_folder AS currentFolder,
   r.fetched_count AS fetchedCount,r.last_error AS lastError,r.started_at AS startedAt,r.updated_at AS updatedAt,r.completed_at AS completedAt`},
		{Name: "sync_queue", Description: "等待同步到邮件服务器的本地操作", From: "imap_op_queue r", ID: "CAST(r.id AS TEXT)", Account: "r.account_id", Fields: "r.id,r.account_id AS accountId,r.message_id AS mailId,r.op_type AS operation,r.target_folder AS targetFolder,r.retry_count AS retryCount,r.last_error AS lastError,r.created_at AS createdAt"},
		{Name: "auto_reply_history", Description: "已触发自动回复的来信发件人及回复时间", From: "auto_reply_sent_log r", ID: "r.sender_email", Account: "r.account_id", Search: "r.sender_email", Fields: "r.account_id AS accountId,r.sender_email AS senderEmail,r.last_replied_at AS lastRepliedAt"},
		{Name: "automations", Description: "工作空间定时与来信自动化任务列表（含任务 ID 与 revision）", From: "agent_automations r", ID: "r.id", Search: "r.name||' '||r.sender||' '||r.subject", Fields: `r.id,r.name,r.cadence,r.local_time AS localTime,r.local_date AS localDate,r.weekday,
   r.account_id AS accountId,r.sender,r.subject,r.enabled,r.revision,r.next_at AS nextAtMs,r.updated_at AS updatedAtMs,r.proposed_by AS proposedBy`},
		{Name: "automation_runs", Description: "自动化任务近期运行记录与状态", From: "agent_automation_runs r", ID: "CAST(r.id AS TEXT)", Search: "r.task_id||' '||r.status||' '||r.reason", Fields: `r.id,r.task_id AS taskId,r.mail_id AS mailId,r.status,r.reason,r.queued_at AS queuedAtMs,r.session_id AS sessionId`},
		{Name: "agent_sessions", Description: "当前工作空间智能体会话列表", From: "agent_sessions r", ID: "r.id", InternalOnly: true, Search: "r.title", Fields: "r.id,r.engine,r.title,r.remote_session_id AS remoteSessionId,r.kb_dir AS knowledgeDir,r.archived,r.created_at AS createdAt,r.updated_at AS updatedAt"},
		{Name: "agent_turns", Description: "当前工作空间智能体已保存对话", From: "agent_turns r", ID: "r.id", InternalOnly: true, Search: "r.session_id||' '||r.content", Fields: "r.id,r.session_id AS sessionId,r.role,r.skill_id AS skillId,r.content,r.tool_traces_json AS toolTracesJson,r.status,r.created_at AS createdAt"},
	}
}
