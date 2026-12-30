package mcpserver

import (
	"encoding/json"
	"fmt"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
	"omnimail/internal/search"
)

const omniSubjectPageSize = 100

// 页面仅在本机工具与共享投影之间传递。通过校验后只交付主题和定位信息。
type omniSubjectPage struct {
	page      search.MessageListPage
	ascending bool
}

func omniSubjectSearch(g *GuardContext, q search.MailSearchQuery) (toolOutcome, error) {
	page, err := search.ListLocalMailbox(g.context(), g.Session.DB, q)
	if err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{Data: omniSubjectPage{page, q.Ascending}, Summary: "检索邮件主题清单"}, nil
}

func mailboxCoverage(data map[string]any, count int, shared bool) {
	more := strField(data, "nextCursor") != ""
	data["count"], data["hasMore"], data["complete"] = count, more, !more
	data["subjectShared"] = shared
	data["scope"] = "本机已同步、符合本次条件且允许共享的邮件"
	if more {
		data["coverage"] = fmt.Sprintf("本页 %d 封，尚有后续位置。需要全部结果时仅沿用当前条件和 nextCursor 续查。", count)
	} else {
		data["coverage"] = fmt.Sprintf("本页 %d 封，当前范围已查完。无需按大小写、排序或子文件夹重复检索。", count)
	}
}

func (p omniSubjectPage) project(g *GuardContext, s config.AppSettings, call omniagent.WorkspaceCall) (omniagent.WorkspaceResult, error) {
	var result omniagent.WorkspaceResult
	items := make([]map[string]string, 0, len(p.page.Items))
	data := map[string]any{"view": "subjects", "nextCursor": ""}
	if !s.AiIncludeSenderAndAttachments {
		data["notice"] = "邮件主题未开启共享，请告知用户。逐封读取也无法获得主题。"
	} else {
		next := p.page.NextCursor
		// 预留覆盖说明、游标与逐项补入的来源编号，整个工具结果控制在 24 KiB 内。
		remaining := 21 << 10
		for i, item := range p.page.Items {
			mail, err := ai.InspectAgentMail(g.context(), g.Session.DB, s, item.ID, false)
			if apperr.CodeOf(err) == apperr.CodeAiSensitiveBlocked || mail.Sensitive {
				continue
			}
			if err != nil {
				return result, err
			}
			if mail.Account != item.AccountID || mail.ReceivedAt != item.ReceivedAtUnixMs || mail.Folder != item.Folder {
				return result, omniagent.ErrScope
			}
			entry := map[string]string{"id": ai.RedactOutgoingPrompt(item.ID), "accountId": ai.RedactOutgoingPrompt(mail.Account), "subject": ai.RedactOutgoingPrompt(mail.SharedSubject)}
			encoded, err := json.Marshal(entry)
			if err != nil {
				return result, err
			}
			if len(encoded)+1 > remaining {
				if i == 0 {
					return result, omniagent.ErrScope
				}
				last := p.page.Items[i-1]
				next = search.MessageCursor(last.ReceivedAtUnixMs, last.ID, p.ascending)
				break
			}
			remaining -= len(encoded) + 1
			items = append(items, entry)
			result.Sources = append(result.Sources, omniagent.Source{Kind: "mail", ID: item.ID, Account: mail.Account, Version: mail.Version, MatchTime: mail.ReceivedAt, MatchFolder: mail.Folder})
			result.ReadMailIDs = append(result.ReadMailIDs, item.ID)
		}
		if next != "" {
			if call.Reference == nil {
				return result, omniagent.ErrScope
			}
			data["nextCursor"] = call.Reference("cursor", next)
		}
	}
	data["items"] = items
	mailboxCoverage(data, len(items), s.AiIncludeSenderAndAttachments)
	raw, err := json.Marshal(data)
	if err != nil {
		return result, err
	}
	result.Text = string(raw)
	return result, g.context().Err()
}
