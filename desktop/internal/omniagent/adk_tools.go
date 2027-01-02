package omniagent

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
)

type toolDefinition struct {
	*schema.ToolInfo
	perform func(invocation, context.Context) (string, error)
}

type mailTool struct {
	*execution
	toolDefinition
}

func (e *execution) queueTools(result ai.AgentResponse) (*schema.Message, error) {
	r := e.run
	result.Text = ""
	r.Rounds = append(r.Rounds, result)
	if err := e.save(r, "running", ""); err != nil {
		return nil, err
	}
	e.pending = result.Calls
	return toolMessage(e.pending), nil
}

func toolMessage(calls []ai.AgentCall) *schema.Message {
	out := make([]schema.ToolCall, len(calls))
	for i, c := range calls {
		out[i] = schema.ToolCall{ID: c.ID, Type: "function", Function: schema.FunctionCall{Name: c.Name, Arguments: string(c.Args)}}
	}
	return schema.AssistantMessage("", out)
}

func (t mailTool) Info(context.Context) (*schema.ToolInfo, error) {
	return t.ToolInfo, nil
}

func (e *execution) unknownTool(ctx context.Context, name, args string) (string, error) {
	if name != "invalid_call" {
		return "", ai.ErrAgentProtocol
	}
	t := mailTool{e, toolDefinition{ToolInfo: &schema.ToolInfo{Name: name}}}
	return t.InvokableRun(ctx, args)
}

// ADK 的串行工具节点会遍历整个批次。挂起后让剩余调用留在检查点，只有本次决定对应的调用可以消费它。
func (t mailTool) InvokableRun(ctx context.Context, args string, _ ...tool.Option) (string, error) {
	r := t.run
	if r.Progress.Waiting != nil {
		return "", nil
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(t.pending) == 0 {
		return "", ai.ErrAgentProtocol
	}
	c := &t.pending[0]
	if c.ID != compose.GetToolCallID(ctx) || c.Name != t.Name || string(c.Args) != args || c.Result != "" {
		return "", ai.ErrAgentProtocol
	}
	r.Elapsed = time.Since(t.started)
	s, _, err := t.settings(ctx, r)
	if err != nil {
		return "", err
	}
	if def, ok := r.workspaceTools[c.Name]; ok {
		return t.invokeWorkspace(ctx, c, def)
	}
	a, src, parseErr := r.parse(*c)
	name := c.Name
	detail := ""
	if parseErr == nil {
		permissionArgs := a
		if name == "search_messages" {
			permissionArgs.Query, parseErr = t.localQuery(r, a.Query)
		}
		if parseErr == nil {
			detail, parseErr = t.permission(ctx, name, permissionArgs, src)
		}
	} else {
		name = "invalid_call"
	}
	if parseErr == nil && name == "request_input" && r.pendingMailChoice(a.Question) {
		r.AskingMail = true
	}
	started := time.Now()
	id := fmt.Sprintf("%s.%d.%d", r.ID, len(r.Rounds), r.Progress.Tools+1)
	trace := agentharness.ToolTraceItem{CallID: id, ToolName: name, Status: "allowed", Summary: "已完成"}
	first := len(r.Extra)
	var result string
	switch {
	case parseErr != nil:
		result = r.callFeedback(*c)
		if result == "" {
			result = "请求无效或资料不在本次范围内。"
		}
		trace.Status, trace.Summary = "invalid", c.Rejection
		if trace.Summary == "" {
			trace.Summary = "请求无效或资料不在本次范围内。"
		}
		if r.callInfo(c.RejectedTool) != nil {
			trace.ToolName = c.RejectedTool
		}
	case r.skipOperation(name, name+":"+digest(src), src.Account):
		result = "用户跳过了这项操作，请根据已有依据回答。"
		trace.Status, trace.Summary = "denied", "已跳过"
	default:
		answer := r.resolved.answer
		if detail != "" {
			if name == "request_input" && r.AskingMail {
				detail = r.mailChoiceQuestion()
				const retry = "这个编号在本次资料里找不到。"
				if r.unknownMailChoice(answer) {
					return "", r.pause(ctx, name, retry+detail)
				}
				if r.resolved.detail == retry+detail {
					detail = r.resolved.detail
				}
			}
			if err := r.confirm(ctx, name, detail); err != nil {
				return "", err
			}
			if name != "request_input" {
				r.Private = true
			}
		}
		timeout := 10 * time.Second
		if name == "run_command" {
			timeout = time.Duration(a.TimeoutSeconds+2) * time.Second
		}
		child, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		result, err = t.perform(invocation{t.Runtime, r, s, name, a, src, answer}, child)
		if err != nil && ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err == nil && r.lastRead.Page != nil {
			trace.Summary = r.lastRead.Page.summary()
			if r.lastRead.Repeated {
				trace.Summary += " · 已复用"
			}
		}
		if err != nil {
			trace.Status, trace.Summary = "error", "资料不完整或操作不可用"
			if result == "" {
				result = "未能完成操作，请说明缺少哪些资料。"
			}
		}
		result = clip(ai.RedactOutgoingPrompt(result), 4000)
	}
	return t.finish(c, trace, result, started, first)
}

func (t mailTool) finish(c *ai.AgentCall, trace agentharness.ToolTraceItem, result string, started time.Time, first int) (string, error) {
	r := t.run
	r.resolved = resolution{}
	if result == "" {
		result = "没有可用的内容。"
	}
	c.Result = result
	if trace.Status == "allowed" {
		if c.Name == "read_automations" && dynamicInquiry(c.Args) {
			t.WorkspaceReads.put(t.Session, r.ID, result)
			r.lastRead.Workspace = true
		}
		r.rememberRead(c, first)
	}
	r.Progress.Tools++
	trace.DurationMs = time.Since(started).Milliseconds()
	r.step = &trace
	r.Traces = append(r.Traces, trace)
	if err := t.save(r, "running", ""); err != nil {
		return "", err
	}
	t.pending = t.pending[1:]
	return result, nil
}
