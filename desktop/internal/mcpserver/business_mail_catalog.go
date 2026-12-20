package mcpserver

func mailBusinessSources() []businessSource {
	return []businessSource{
		{Name: "folders", Description: "真实邮箱文件夹、远端数量及历史完整度", From: "remote_mailboxes r", ID: "r.id", Account: "r.account_id", Search: "r.remote_name||' '||r.local_folder", Fields: `r.id,r.account_id AS accountId,r.remote_name AS remoteName,r.local_folder AS folder,
   r.total_count AS totalCount,r.unread_count AS unreadCount,r.history_exhausted AS historyExhausted,r.updated_at AS updatedAt`},
		{Name: "message_labels", Description: "邮件与标签关联", From: "message_labels r JOIN messages m ON m.id=r.message_id", ID: "r.message_id", Account: "m.account_id", Fields: "r.message_id AS mailId,r.label_id AS labelId"},
		{Name: "drafts", Description: "完整草稿、收件人、正文、附件和会议邀请", From: "drafts r", ID: "r.id", Account: "r.account_id", Search: "r.subject||' '||r.body_text||' '||r.to_json", InternalOnly: true, Fields: `r.id,r.account_id AS accountId,r.mode,r.reply_to_mail_id AS replyToMailId,r.to_json AS recipientsJson,
   r.cc_json AS ccJson,r.bcc_json AS bccJson,r.subject,r.body_text AS bodyText,r.body_html AS bodyHtml,
   r.attachments_json AS attachmentsJson,r.calendar_invite_json AS calendarInviteJson,r.scheduled_at AS scheduledAt,r.updated_at AS updatedAt`},
		{Name: "outbox", Description: "待发送、定时发送、失败和已完成的投递任务", From: "outbox_jobs r LEFT JOIN messages m ON m.id=r.message_id", ID: "r.id", Account: "r.account_id", Search: "r.state||' '||coalesce(m.subject,'')", InternalOnly: true, Fields: `r.id,r.account_id AS accountId,r.draft_id AS draftId,r.message_id AS mailId,r.state,r.envelope_json AS envelopeJson,
   r.not_before_at AS notBeforeAt,r.retry_count AS retryCount,r.last_error AS lastError,r.created_at AS createdAt,r.updated_at AS updatedAt,
   coalesce(m.subject,'') AS subject,coalesce(m.body_text,'') AS bodyText`},
		{Name: "ai_insights", Description: "已保存的邮件摘要、拟稿、正文分析和问答", From: "ai_insights r JOIN messages m ON m.id=r.message_id", ID: "r.message_id", Account: "m.account_id", Search: "m.subject||' '||r.insight_json||' '||r.chat_turns_json", InternalOnly: true, Fields: "r.message_id AS mailId,r.model_name AS model,r.insight_json AS insightJson,r.chat_turns_json AS chatTurnsJson,r.updated_at AS updatedAt"},
		{Name: "translations", Description: "已有邮件翻译及分段进度", From: "mail_translations r JOIN messages m ON m.id=r.mail_id", ID: "r.mail_id", Account: "m.account_id", Search: "m.subject||' '||r.subject_translated", InternalOnly: true, Fields: `r.mail_id AS mailId,r.target_lang AS targetLanguage,r.provider,r.subject_translated AS subject,
   r.segments_json AS segmentsJson,r.status,r.total_segments AS totalSegments,r.completed_segments AS completedSegments,r.updated_at AS updatedAt`},
		{Name: "mail_participants", Description: "邮件参与者与联系人往来关联", From: "message_participants r JOIN messages m ON m.id=r.message_id", ID: "r.message_id", Account: "m.account_id", Search: "r.peer_email||' '||r.peer_name", Fields: "r.message_id AS mailId,m.account_id AS accountId,r.peer_email AS email,r.peer_name AS name,r.role"},
	}
}
