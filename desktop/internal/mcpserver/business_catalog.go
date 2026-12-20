package mcpserver

type businessSource struct {
	Name         string
	Description  string
	From         string
	Fields       string
	ID           string
	Account      string
	Search       string
	Where        string
	InternalOnly bool
}

func businessSources() []businessSource {
	sources := append(peopleBusinessSources(), mailBusinessSources()...)
	return append(sources, operationBusinessSources()...)
}

func peopleBusinessSources() []businessSource {
	return []businessSource{
		{Name: "accounts", Description: "邮箱身份、签名、协议、连接及同步状态", From: "accounts r", ID: "r.id", Account: "r.id", Search: "r.name||' '||r.email", Fields: `r.id,r.name,r.email,r.short_tag AS shortTag,r.provider,r.protocol,r.status,r.last_error AS lastError,
   r.last_synced_at AS lastSyncedAt,r.sender_name AS senderName,r.reply_to AS replyTo,r.signature,
   r.is_default AS isDefault,r.offline_window_days AS offlineWindowDays,r.send_mode AS sendMode`},
		{Name: "contacts", Description: "完整联系人、备用邮箱、公司、职务、电话、备注、分组和往来计数", From: "contacts r", ID: "r.id", Search: "r.name||' '||r.email||' '||r.company||' '||r.note||' '||coalesce((SELECT group_concat(email,' ') FROM contact_aliases WHERE contact_id=r.id),'')", Fields: `r.id,r.name,r.email,r.company,r.title,r.phone,r.note,r.source_account_id AS sourceAccountId,
   r.groups_json AS groupsJson,r.is_vip AS vip,r.is_blocked AS blocked,r.mail_count AS mailCount,r.last_contact_at AS lastContactAt,
   (SELECT json_group_array(email) FROM contact_aliases WHERE contact_id=r.id) AS alternateEmailsJson`},
		{Name: "contact_groups", Description: "全部联系人分组", From: "contact_groups r", ID: "r.name", Search: "r.name", Fields: "r.name"},
		{Name: "contact_aliases", Description: "联系人主地址与备用邮箱对应关系", From: "contact_aliases r", ID: "r.email", Search: "r.email", Fields: "r.email,r.contact_id AS contactId"},
		{Name: "blacklist", Description: "发件人及域名黑名单和拦截统计", From: "blacklist_entries r", ID: "r.id", Search: "r.target||' '||r.reason", Fields: "r.id,r.target,r.kind,r.reason,r.blocked_count AS blockedCount,r.added_at AS addedAt"},
		{Name: "labels", Description: "全部邮件标签及颜色", From: "labels r", ID: "r.id", Search: "r.name", Fields: "r.id,r.name,r.color"},
	}
}
