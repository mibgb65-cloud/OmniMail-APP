package omniagent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"omnimail/internal/ai"
)

const retiredRead = "这份资料已被本次操作更新，请按需重新读取。"

// 当前任务自己修改了正在编辑的草稿。只接受写入回执对应的准确版本，
// 其他来源或共享设置变化仍由正常的逐步核验处理。
func (t mailTool) afterWorkspaceWrite(ctx context.Context, name string, out WorkspaceResult) {
	if name == "update_messages" {
		t.run.recordMailMove(out.Text)
		return
	}
	if len(out.DraftVersions) == 0 || (name != "update_draft" && name != "ui_open_compose_prefill") {
		return
	}
	var receipt struct{ DraftID, AccountID string }
	if json.Unmarshal([]byte(out.Text), &receipt) != nil || receipt.DraftID == "" {
		return
	}
	r := t.run
	s, cfg, err := t.currentScope(r)
	if err != nil {
		return
	}
	r.retireDraftReads("", receipt.DraftID)
	changed := false
	for i, src := range r.Sources {
		if src.Kind != "draft" || strings.TrimPrefix(src.ID, "draftmsg-") != receipt.DraftID {
			continue
		}
		current, err := pinSource(ctx, t.Session.DB, t.Session.ProfileDir, s, Source{Kind: "draft", ID: src.ID, Account: receipt.AccountID}, false)
		if err != nil || current.Version != out.DraftVersions[receipt.DraftID] {
			return
		}
		r.Sources[i] = current
		selected := &r.Progress.Sources[i]
		selected.AccountID, selected.Read = current.Account, false
		r.retireDraftReads(selected.Ref, receipt.DraftID)
		changed = true
	}
	if !changed {
		return
	}
	r.Scope = scope(s, cfg, r)
	r.Context, r.Trace = "", ""
	r.Progress.Notes, r.Progress.Recall = nil, nil
	r.Progress.Summary, r.Progress.MemoryCount = "", 0
	r.Progress.Replies = nil
}

// 仅接受本次提交回执中的目标文件夹。保留原账号、内容指纹、收信时间及所有其他资料的核验。
func (r *Run) recordMailMove(receipt string) {
	var change struct{ MailIDs, ActionsApplied []string }
	if json.Unmarshal([]byte(receipt), &change) != nil {
		return
	}
	for _, action := range change.ActionsApplied {
		target, ok := strings.CutPrefix(action, "move:")
		if !ok || target == "" || target == "spam" || target == "trash" {
			continue
		}
		for _, item := range r.Progress.Sources {
			if item.Kind != "mail" || !slices.Contains(change.MailIDs, item.ID) {
				continue
			}
			mail, found := r.mailByRef(item.Ref)
			r.applyMatch(&mail, item.Ref)
			if found && mail.MatchFolder != "" {
				r.rememberMatch(item.Ref, mail.MatchTime, target)
			}
		}
	}
}

func (r *Run) retireDraftReads(ref, id string) {
	index := 0
	for _, round := range r.Rounds {
		for i := range round.Calls {
			call := &round.Calls[i]
			if _, ok := r.Reads[index]; ok {
				var args struct{ Ref, DraftID string }
				_ = json.Unmarshal(call.Args, &args)
				if (call.Name == "read_selected_mail" && args.Ref == ref) || (call.Name == "get_draft" && canonicalDraftID(args.DraftID) == id) {
					delete(r.Reads, index)
					call.Result = retiredRead
				}
			}
			index++
		}
	}
}

var errSourceUpdated = errors.New("本次写入已更新依据")

// 只有业务回执指向已引用的对象时才按正常写入收尾。其他撤权或外部修改走原有失败路径。
func (t mailTool) updatedEvidence(ctx context.Context, name string, out WorkspaceResult) bool {
	r := t.run
	if _, _, err := t.currentScope(r); err != nil {
		return false
	}
	var receipt struct {
		UID, AccountID, DraftID, ID string
		MailIDs, ActionsApplied     []string
	}
	if json.Unmarshal([]byte(out.Text), &receipt) != nil {
		return false
	}
	switch name {
	case "delete_draft":
		return slices.ContainsFunc(r.Sources, func(src Source) bool {
			return src.Kind == "draft" && strings.TrimPrefix(src.ID, "draftmsg-") == receipt.DraftID
		})
	case "upsert_calendar_event":
		for _, check := range r.Calendars {
			if check.Source.Account == receipt.AccountID && checkCalendars(ctx, t.Session.DB, r) != nil {
				return true
			}
		}
		return slices.ContainsFunc(r.Sources, func(src Source) bool {
			return src.Kind == "calendar" && src.Account == receipt.AccountID && t.workspaceRef(r.ID, "uid", src.ID) == receipt.UID
		})
	case "upsert_contact":
		return slices.ContainsFunc(r.Sources, func(src Source) bool { return src.Kind == "contact" && src.ID == receipt.ID })
	case "update_messages":
		if !slices.Contains(receipt.ActionsApplied, "move:spam") && !slices.Contains(receipt.ActionsApplied, "move:trash") {
			return false
		}
		for _, src := range r.Progress.Sources {
			if src.Kind == "mail" && slices.Contains(receipt.MailIDs, src.ID) {
				return true
			}
		}
	}
	return false
}

// 新建与投递不可因模型重复调用而新增第二份对象。标记、修改等操作允许用户按任务顺序改回。
func singleWrite(c *ai.AgentCall) bool {
	switch c.Name {
	case "send_draft", "create_draft", "propose_automation", "ui_open_compose_prefill":
		return true
	case "upsert_calendar_event", "upsert_label", "upsert_contact", "upsert_inbox_rule":
		var args struct{ UID, ID string }
		return json.Unmarshal(c.Args, &args) == nil && strings.TrimSpace(args.UID) == "" && strings.TrimSpace(args.ID) == ""
	}
	return false
}
