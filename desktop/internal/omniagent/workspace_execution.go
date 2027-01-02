package omniagent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func (rt Runtime) prepareWorkspace(ctx context.Context, r *Run, c ai.AgentCall, d workspaceTool) (WorkspaceOperation, error) {
	var op WorkspaceOperation
	if r.Background && !config.TaskToolAllowed(r.Access, d.name) || r.Skill != "" || rt.Workspace == nil || d.validate(c.Args) != nil {
		return op, ErrScope
	}
	args, err := rt.workspaceArgs(r, c)
	if err != nil || d.validate(args) != nil {
		return op, errArguments
	}
	shareText := ai.RedactOutgoingPrompt
	if d.name == "search_contacts" || d.name == "read_business_data" && isContactRead(c.Args) {
		shareText = func(text string) string { return rt.addressText(r, text) }
	}
	op, err = rt.Workspace.PrepareOmniTool(ctx, rt.Session, WorkspaceCall{
		TaskAccess: r.Access, TurnID: r.ID, Name: d.name, ReadOnly: d.readOnly, Args: args, Snapshot: r.WorkspaceSnapshot,
		ShareText: shareText,
		CheckSend: func(ctx context.Context, tx *sql.Tx) error { return rt.checkBeforeSend(ctx, tx, r) },
		Reference: func(kind, value string) string { return rt.workspaceRef(r.ID, kind, value) },
	})
	if err != nil {
		return op, err
	}
	if op.Detail == "" {
		title, _, _ := strings.Cut(d.info.Desc, "。")
		op.Detail = title + "。"
		if d.readOnly {
			op.Detail += "将按共享设置把结果提供给模型。"
		}
		if string(args) != "{}" {
			op.Detail += "\n" + string(args)
		}
	}
	return op, nil
}

func (t mailTool) invokeWorkspace(ctx context.Context, c *ai.AgentCall, d workspaceTool) (string, error) {
	r := t.run
	started := time.Now()
	trace := agentharness.ToolTraceItem{CallID: fmt.Sprintf("%s.%d.%d", r.ID, len(r.Rounds), r.Progress.Tools+1), ToolName: t.Name, Status: "allowed", Summary: "已完成"}
	key := t.callKey(r, *c)
	finish := func(status, summary, result string) (string, error) {
		if status == "error" || summary == "已跳过" {
			r.noteDraftFailure(c, r.Progress.Tools+1)
		}
		if status == "error" && !d.readOnly {
			r.Progress.Partial = true
			if d.name == "send_draft" {
				summary = sendFailure(result)
			}
		}
		trace.Status, trace.Summary = status, summary
		return t.finish(c, trace, result, started, len(r.Extra))
	}
	var search struct{ AccountID, View string }
	if d.name == "search_messages" {
		_ = json.Unmarshal(c.Args, &search)
	}
	if r.skipOperation(c.Name, key, search.AccountID) {
		return finish("denied", "已跳过", "用户跳过了这项操作，请尊重这一决定。")
	}
	lookupKey := t.lookupKey(r, *c)
	if prior, value := t.cachedLookup(r, lookupKey); value != "" {
		r.lastRead = prior
		result := reuseLookup(value, prior.Refs)
		t.WorkspaceReads.put(t.Session, r.ID, result)
		return finish("allowed", "已复用本次结果", result)
	}
	if !d.readOnly && singleWrite(c) {
		if result, success := t.previousWrite(r, key); result != "" {
			if !success {
				return finish("denied", "已阻止重复执行", "相同操作上次未完成，请先核对结果。")
			}
			return finish("denied", "已阻止重复执行", "相同操作已完成，沿用原回执："+result)
		}
	}
	op, err := t.prepareWorkspace(ctx, r, *c, d)
	if err != nil {
		return finish("error", "操作条件不满足", workspaceError(err))
	}
	if err = r.checkDraftCall(c, op.Version); err != nil {
		return finish("error", "草稿需要重新核对", workspaceError(err))
	}
	if r.resolved.version != op.Version {
		r.resolved = resolution{}
	}
	if err = r.confirm(ctx, c.Name, op.Detail); err != nil {
		r.ApprovalVersion = op.Version
		return "", err
	}
	r.Private = true
	if !d.readOnly {
		// 先用任务序号占用本次写入。若进程在提交与回执落盘之间中断，恢复时只提示核对。
		r.PendingWrite = key
		if err = t.save(r, "running", ""); err != nil {
			return "", err
		}
		if _, _, err = t.settings(ctx, r); err != nil {
			r.PendingWrite = ""
			return "", err
		}
	}
	child, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := op.Execute(child)
	if err != nil && d.readOnly && ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil && !d.readOnly && (child.Err() != nil || errors.Is(err, ErrWriteUncertain)) {
		return "", ErrWriteUncertain
	}
	r.PendingWrite = ""
	if apperr.CodeOf(err) == apperr.CodeDraftRestoreFailed {
		return finish("error", restoreFailed, restoreFailed)
	}
	if err != nil {
		return finish("error", "操作未完成", workspaceError(err))
	}
	for _, mail := range out.Sources {
		ref := r.mailRef(mail)
		if ref == "" {
			ref = r.addMailSource(t.Runtime, mail)
		} else if mail.MatchFolder != "" {
			r.rememberMatch(ref, mail.MatchTime, mail.MatchFolder)
		}
		if slices.Contains(out.ReadMailIDs, mail.ID) {
			r.markRead(ref)
			r.lastRead.Refs = append(r.lastRead.Refs, ref)
		}
	}
	if out.File != nil && !slices.Contains(r.WorkspaceFiles, *out.File) {
		r.WorkspaceFiles = append(r.WorkspaceFiles, *out.File)
	}
	r.noteDrafts(c, out)
	result := out.Text
	if d.readOnly {
		r.lastRead.LookupKey = lookupKey
		if c.Name == "search_mailbox" {
			r.lastRead.SubjectsOnly = search.View == "subjects"
			result, trace.Summary = mailboxResult(result, r.lastRead.Refs)
		}
		t.WorkspaceReads.put(t.Session, r.ID, result)
	} else {
		trace.Summary = r.workspaceReceipt(d.name, result)
		t.afterWorkspaceWrite(ctx, d.name, out)
	}
	value, err := t.finish(c, trace, result, started, len(r.Extra))
	if err == nil && !d.readOnly && t.updatedEvidence(ctx, d.name, out) {
		return "", errSourceUpdated
	}
	return value, err
}

func (rt Runtime) previousWrite(r *Run, key string) (string, bool) {
	i := 0
	for _, round := range r.Rounds {
		for _, call := range round.Calls {
			if i < len(r.Traces) && r.Traces[i].Status != "denied" && key == rt.callKey(r, call) {
				return call.Result, r.Traces[i].Status == "allowed"
			}
			i++
		}
	}
	return "", false
}

func workspaceError(err error) string {
	switch apperr.CodeOf(err) {
	case apperr.CodeReceiveOnly, apperr.CodeMcpRateLimited, apperr.CodeMcpAttachmentBlocked, apperr.CodeInvalidInput:
		return clip(ai.RedactOutgoingPrompt(err.Error()), 300)
	}
	return "工作空间操作未完成，请核对对象、权限和参数。请勿重复执行，请向用户说明情况。"
}
