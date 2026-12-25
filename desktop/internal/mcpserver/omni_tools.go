package mcpserver

import (
	"context"
	"encoding/json"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
	"omnimail/internal/profilemgr"
)

// Omni AI 直接在进程内调用已有业务工具，无需监听端口或签发外部连接凭据。
func (m *Manager) OmniTools() []omniagent.WorkspaceTool {
	client := internalAgentClient("", "Omni AI", "generic", 0)
	catalog := m.visibleTools(client)
	tools := make([]omniagent.WorkspaceTool, 0, len(catalog))
	for _, spec := range catalog {
		switch spec.Name {
		case "search_messages":
			spec.Description = "按关键词和筛选条件分页检索已同步邮件。支持 from:、to:、in:、label:、has:attachment、is:unread、is:starred。各条件取交集。保持原筛选条件，传 nextCursor 作为 cursor 继续。"
		case "get_workspace_context":
			spec.Description = "查看任务提交时的视图和已选资料标识。聊天视图或所选对话中的 peerKey 可用于 get_conversation。"
		case "configure_smart_filing":
			spec.Description = "修改指定 IMAP 邮箱的智能归类开关，或用 previewOnly=true 获取匹配数量。"
		case "send_draft":
			spec.Description = "把已有草稿加入发件箱，返回 jobId 和 undoUntil，至少有 10 秒撤销期。仅 queued 表示已排队，实际投递状态查 get_outbox_status。"
		case "read_attachment", "read_knowledge_file", "read_draft_attachment":
			spec.Description = "读取附件或资料库文档的纯文本。续读时按上次返回的 nextOffset 和 contentSha256 分别传 offset 和 version。"
		case "get_message":
			spec.Description = "按 mailId 获取允许共享的邮件正文和前 5 个附件编号，长正文按 nextOffset 续读。用 list_attachments 查询全部附件和文件名。"
		case "get_conversation":
			spec.Description = "按 peerKey 分页读取同一对话，可用 get_workspace_context 或 list_conversations 的标识。传 nextBeforeCursor 作为 beforeCursor 续读更早邮件。"
		case "get_thread":
			spec.Description = "按邮件 ID 或 threadId 分页读取同组往来中可共享的邮件节选。保持 id 不变，传 nextCursor 作为 cursor 继续。"
		}
		spec.InputSchema = omniReadSchema(spec.Name, spec.InputSchema)
		tools = append(tools, omniagent.WorkspaceTool{Name: spec.Name, Description: spec.Description, InputSchema: spec.InputSchema, ReadOnly: spec.Annotations.ReadOnlyHint})
	}
	return tools
}

func (m *Manager) activeOmniSession(ctx context.Context, sess *profilemgr.Session) bool {
	if sess == nil || m.profMgr == nil || ctx.Err() != nil || sess.Ctx.Err() != nil {
		return false
	}
	active, err := m.profMgr.ActiveSession()
	return err == nil && active == sess
}

func (m *Manager) PrepareOmniTool(ctx context.Context, sess *profilemgr.Session, call omniagent.WorkspaceCall) (omniagent.WorkspaceOperation, error) {
	var op omniagent.WorkspaceOperation
	if !m.activeOmniSession(ctx, sess) {
		return op, omniagent.ErrScope
	}
	snap := WorkspaceContextDTO{ProfileID: sess.Meta.ID}
	if len(call.Snapshot) > 0 && (json.Unmarshal(call.Snapshot, &snap) != nil || snap.ProfileID != sess.Meta.ID || snap.Validate() != nil) {
		return op, omniagent.ErrScope
	}
	client := internalAgentClient("", "Omni AI", "generic", time.Now().UnixMilli())
	route, ok := m.toolRoutes()[call.Name]
	if !ok || !canCallRoute(client, route) {
		return op, omniagent.ErrScope
	}
	lease := &ephemeralLease{ProfileID: sess.Meta.ID, EngineName: "omni", PinnedWorkspace: &snap}
	g := &GuardContext{projectMaterial: ai.RedactOutgoingPrompt, Ctx: ctx, Session: sess, Client: client, EffectiveClientName: client.Name, InternalLease: lease}
	if call.Name == "list_drafts" {
		g.omniDraftVersions = make(map[string]string)
	}
	var args json.RawMessage
	var err error
	switch call.Name {
	case "get_thread":
		args, err = omniThreadArgs(g, call)
		call.Args = args
	case "upsert_calendar_event", "set_calendar_completed":
		args, err = omniCalendarArgs(g, call)
		call.Args = args
	default:
		args, err = omniReadArgs(call)
	}
	if err != nil {
		return op, err
	}
	detail, err := omniOperationDetail(g, call)
	if err != nil {
		return op, err
	}
	op.Detail = detail
	if g.omniDraft != nil {
		op.Version = g.omniDraft.version
		g.omniDraft.checkSend = call.CheckSend
	} else if g.omniCalendar != nil {
		op.Version = g.omniCalendar.version()
	}
	op.Execute = func(child context.Context) (omniagent.WorkspaceResult, error) {
		if !m.activeOmniSession(child, sess) {
			return omniagent.WorkspaceResult{}, omniagent.ErrScope
		}
		id, err := ensureInternalShadowClient(sess.DB, "omni")
		if err != nil {
			return omniagent.WorkspaceResult{}, err
		}
		lease.ctx, lease.ShadowClientID = child, id
		g.Ctx, g.Client.ID = child, id
		data, err := m.invokeTool(g, call.Name, args)
		if err != nil {
			return omniagent.WorkspaceResult{}, err
		}
		out, err := omniToolResult(g, config.LoadProfileSettings(sess.ProfileDir), call, data)
		if err != nil && !call.ReadOnly {
			return out, omniagent.ErrWriteUncertain
		}
		return out, err
	}
	return op, nil
}
