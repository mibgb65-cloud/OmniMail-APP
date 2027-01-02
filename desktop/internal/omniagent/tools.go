package omniagent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/config"
)

func (rt Runtime) permission(ctx context.Context, name string, a arguments, src Source) (string, error) {
	switch name {
	case "request_input":
		return a.Question, nil
	case "read_selected_mail":
		if src.Kind == "upload" && strings.HasPrefix(src.Mime, "image/") {
			return "读取并发送所选图片 " + rt.title(src) + " 给模型", nil
		}
		if src.Kind == "contact" || src.Kind == "knowledge" || src.Kind == "attachment" || src.Kind == "draft" || src.Kind == "upload" {
			return "读取并发送所选资料 " + rt.title(src) + " 的文字片段给模型", nil
		}
		return "", nil
	case "run_command":
		return commandPermission(a)
	case "read_automations":
		return rt.automationReadPermission(ctx, a)
	case "reply_preview", "calendar_preview", "automation_preview", "configure_automation":
		return "", nil
	}
	account := "当前工作空间全部邮箱"
	if src.Account != "" {
		if err := rt.Session.DB.QueryRowContext(ctx, `SELECT email FROM accounts WHERE id=?`, src.Account).Scan(&account); err != nil {
			return "", err
		}
	} else if name != "search_messages" {
		return "", ErrScope
	}
	if name == "get_thread" && src.Kind == "mail" {
		return account + " · 查看与“" + rt.title(src) + "”相关的最近 5 封往来邮件，并将正文节选发送给模型。", nil
	}
	if _, _, err := a.window(); err != nil {
		return "", err
	}
	period := account + " · " + a.Start + " 至 " + a.End
	switch name {
	case "find_free_slots":
		if _, _, _, err := a.appointment(); err != nil {
			return "", ErrScope
		}
		return period + fmt.Sprintf(" · 核对 %s 起的 %d 分钟并查找空闲时段，仅向模型提供忙闲时间。", a.Requested, a.Minutes), nil
	case "search_messages":
		if a.History {
			period = account + " · 全部已同步历史至 " + a.End
		}
		if a.Cursor != "" {
			period += " · 下一页"
		}
		query, groups := searchTerms(a.Query, a.Alternatives)
		for _, terms := range groups {
			query = strings.TrimSpace(query + " （" + strings.Join(terms, " 或 ") + "）")
		}
		return period + " · 在本机按发件人、主题和正文搜索“" + query + "”，按共享设置将本页最多 5 封匹配邮件的节选发送给模型。", nil
	}
	return "", ErrScope
}

// invocation 只含当前调用已复核的设置、参数和来源。
type invocation struct {
	Runtime
	run      *Run
	settings config.AppSettings
	name     string
	args     arguments
	source   Source
	answer   string
}

func (i invocation) input(context.Context) (string, error) {
	i.run.applyMailChoice(i.answer)
	if i.run.workspaceTools != nil && len(ai.AgentAddresses(i.answer)) > 0 {
		i.run.Private = true
		return i.addressText(i.run, i.answer), nil
	}
	return ai.RedactOutgoingPrompt(i.answer), nil
}

func (i invocation) readSelected(ctx context.Context) (string, error) {
	text, err := i.read(ctx, i.run, i.settings, i.args, i.source)
	if err == nil {
		i.run.markRead(i.args.Ref)
		i.run.lastRead = readRecord{Refs: []string{i.args.Ref}}
	}
	return text, err
}

func (i invocation) findSlots(ctx context.Context) (string, error) {
	result, err := freeSlots(ctx, i.Session.DB, i.source, i.args)
	if err != nil {
		return "", err
	}
	return i.run.addCalendarEvidence(i.source, i.args, result), nil
}

func (i invocation) searchMail(ctx context.Context) (string, error) {
	return i.search(ctx, i.run, i.settings, i.name, i.args, i.source)
}

func (i invocation) preview(context.Context) (string, error) {
	r, src, a := i.run, i.source, i.args
	if i.name == "calendar_preview" && (!r.skillEvidence(src.Account) || !r.validSlot(src.Account, a)) {
		return "请从已核对的可用时段选择日程。", ErrScope
	}
	p, err := proposal(i.name, a, src)
	if err != nil {
		return "", err
	}
	if p.Kind == "automation_preview" && r.available("configure_automation") {
		start, err := time.Parse(time.RFC3339, p.Start)
		if err != nil || !start.After(time.Now()) {
			return "请选择将来的运行时间。", ErrScope
		}
		return r.addAutomationPreview(oneTimeTask(p, start))
	}
	p.ID = fmt.Sprintf("P%d", len(r.Progress.Proposals)+1)
	r.Progress.Proposals = append(r.Progress.Proposals, p)
	return "已生成预览，等待用户确认。", nil
}

func (i invocation) reply(context.Context) (string, error) {
	r, src, a := i.run, i.source, i.args
	if (src.Kind != "mail" && src.Kind != "draft") || strings.TrimSpace(a.Body) == "" {
		return "", ErrScope
	}
	if !r.skillEvidence(src.Account) {
		return "请先核对技能需要的日程或资料库文件。", ErrScope
	}
	if !r.readRef(a.Ref) || r.subjectsOnly(a.Ref) || !r.validReferences(a.Body) || !r.validTimes(a.Body, src.Account, false) {
		return "请先阅读原文并核对建议时间。", ErrScope
	}
	reply := agentharness.OmniReply{Ref: a.Ref, Body: a.Body, MailID: src.ID}
	if src.Kind == "draft" {
		reply.MailID = ""
		reply.DraftID = src.ID
	}
	for i, prior := range r.Progress.Replies {
		if prior.Ref == a.Ref {
			r.Progress.Replies[i] = reply
			return "已更新预览，等待用户操作。", nil
		}
	}
	r.Progress.Replies = append(r.Progress.Replies, reply)
	return "已生成回复预览，尚未保存或发送。", nil
}
