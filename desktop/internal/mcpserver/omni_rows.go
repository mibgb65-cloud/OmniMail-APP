package mcpserver

import (
	"strings"

	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

// 日历和业务目录对邮件关联字段的命名不同，均按当前共享规则复查原信。
func filterOmniRows(g *GuardContext, s config.AppSettings, out *omniagent.WorkspaceResult, obj map[string]any, call omniagent.WorkspaceCall) {
	key := "items"
	if call.Name == "list_calendar_events" {
		key = "events"
	}
	rows, ok := obj[key].([]any)
	if !ok {
		return
	}
	kept := rows[:0]
	conflicts := 0
	for _, item := range rows {
		row, _ := item.(map[string]any)
		if id := firstNonEmpty(strField(row, "mailId"), strField(row, "messageId")); id != "" {
			if !pinOmniMail(g, s, out, id, false) {
				continue
			}
			for _, key := range []string{"senderName", "senderEmail", "subject", "bodyText", "email", "name", "segments", "segmentsJson"} {
				if key == "name" && obj["resource"] == nil {
					continue
				}
				delete(row, key)
			}
		}
		if call.Name == "list_attachments" && call.Reference != nil {
			row["id"] = call.Reference("attachmentId", strField(row, "id"))
		}
		if uid := strField(row, "uid"); uid != "" && call.Reference != nil {
			row["uid"] = call.Reference("uid", uid)
		}
		if row["conflict"] == true {
			conflicts++
		}
		kept = append(kept, row)
	}
	obj[key], obj["count"] = kept, len(kept)
	if key == "events" {
		obj["conflictCount"] = conflicts
	}
}

func omniWorkspaceRefs(obj map[string]any, reference func(string, string) string) {
	peerKey := func(id string) string {
		if !strings.Contains(id, ":") {
			id = "email:" + id
		}
		return reference("peerKey", id)
	}
	if email := strField(obj, "selectedPeerEmail"); email != "" {
		obj["selectedPeerEmail"] = reference("peerEmail", email)
		obj["peerKey"] = peerKey(email)
	}
	refs, _ := obj["references"].([]any)
	for _, item := range refs {
		ref, _ := item.(map[string]any)
		id := strField(ref, "id")
		switch ref["kind"] {
		case "calendar", "todo":
			ref["id"] = reference("uid", id)
		case "conversation":
			ref["id"] = peerKey(id)
			ref["peerKey"] = ref["id"]
		case "peer":
			ref["id"] = reference("peerEmail", id)
			ref["peerKey"] = peerKey(id)
		}
	}
}

// 业务目录只允许定位历史记录和派生数据。查询条件也只使用对模型可见的字段。
func visibleBusinessSources(g *GuardContext) []businessSource {
	sources := businessSources()
	if g.InternalLease == nil || g.InternalLease.EngineName != "omni" {
		return sources
	}
	for i := range sources {
		item := &sources[i]
		switch item.Name {
		case "ai_insights":
			item.Description = "邮件分析记录的模型与更新时间"
			item.Search = "r.model_name"
			item.Fields = "r.message_id AS mailId,r.model_name AS model,r.updated_at AS updatedAt"
		case "translations":
			item.Search = "r.target_lang||' '||r.provider"
			item.Fields = "r.mail_id AS mailId,r.target_lang AS targetLanguage,r.provider,r.status,r.total_segments AS totalSegments,r.completed_segments AS completedSegments,r.updated_at AS updatedAt"
		case "agent_sessions":
			item.Search = "r.engine"
			item.Fields = "r.id,r.engine,r.archived,r.created_at AS createdAt,r.updated_at AS updatedAt"
		case "agent_turns":
			item.Description = "智能体对话轮次、角色与状态"
			item.Search = "r.session_id"
			item.Fields = "r.id,r.session_id AS sessionId,r.role,r.skill_id AS skillId,r.status,r.created_at AS createdAt"
		case "outbox":
			item.Search = "r.state"
			item.Fields = "r.id,r.account_id AS accountId,r.draft_id AS draftId,r.message_id AS mailId,r.state,r.not_before_at AS notBeforeAt,r.retry_count AS retryCount,r.created_at AS createdAt,r.updated_at AS updatedAt"
		case "drafts":
			item.Description = "草稿位置与更新时间，正文请用 get_draft 读取"
			item.Search = "r.id"
			item.Fields = "r.id,r.account_id AS accountId,r.mode,r.scheduled_at AS scheduledAt,r.updated_at AS updatedAt"
		}
	}
	return sources
}
