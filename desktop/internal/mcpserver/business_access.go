package mcpserver

import (
	"context"

	"omnimail/internal/ai"
)

func internalAgentRead(gctx *GuardContext) bool {
	return gctx != nil && gctx.InternalLease != nil
}

func classifyReadableMessage(gctx *GuardContext, id string) ai.SensitiveClassification {
	return classifyStoredMessage(gctx.Session.DB, id, internalAgentRead(gctx))
}

func (gctx *GuardContext) context() context.Context {
	if gctx.Ctx != nil {
		return gctx.Ctx
	}
	if gctx.Session != nil && gctx.Session.Ctx != nil {
		return gctx.Session.Ctx
	}
	return context.Background()
}

// 外部持久连接的业务目录和实际查询执行相同的分项授权检查。
func canReadSource(g *GuardContext, source businessSource) bool {
	if internalAgentRead(g) {
		return true
	}
	if source.InternalOnly {
		return false
	}
	switch source.Name {
	case "contacts", "contact_groups", "contact_aliases", "blacklist":
		return canCallTool(g.Client, ScopeReadContacts)
	case "calendar", "todos":
		return canCallTool(g.Client, ScopeReadCalendar)
	case "mail_participants", "message_labels", "accounts", "rule_hits":
		return canCallTool(g.Client, ScopeReadMeta)
	case "folders":
		return canCallTool(g.Client, ScopeReadFolders)
	default:
		return true
	}
}

// 将进行中的资料读取同时绑定到 HTTP 请求、工作空间和单轮授权。
func (g *GuardContext) bindRequest(parent context.Context) func() {
	lifetime := g.Session.Ctx
	if lease := g.InternalLease; lease != nil && lease.ctx != nil {
		lifetime = lease.ctx
	}
	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(lifetime, cancel)
	if lifetime.Err() != nil {
		cancel()
	}
	g.Ctx = ctx
	return func() { stop(); cancel() }
}
