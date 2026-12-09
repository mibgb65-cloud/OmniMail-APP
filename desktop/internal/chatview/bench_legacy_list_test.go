package chatview

import (
	"database/sql"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
)

// 固定测量默认 direct 标签页；按旧入口聚合完整 DTO，不只统计会话条数。
func legacyBenchList(db *sql.DB) (any, error) {
	idx := legacyBenchIdentity(db)
	rows, err := legacyBenchRows(db, "", benchNow)
	if err != nil {
		return nil, err
	}
	accMap := make(map[string]*convAccum)
	var accOrder []*convAccum
	for _, r := range rows {
		cl := legacyBenchClassify(idx, r)
		a, seen := accMap[cl.peerKey]
		if !seen {
			p, _, _ := mailproto.StripQuotedMailBody(r.bodyText, r.bodyHTML)
			r.preview = mailsignal.CleanChatPreview(r.snippet, r.bodyText, r.bodyHTML, p)
			ts := r.receivedAt
			if ts <= 0 {
				ts = r.sentAt
			}
			a = newConvAccum(cl, r.rawChatMsg, ts)
			accMap[cl.peerKey] = a
			accOrder = append(accOrder, a)
		}
		a.hasOutgoing = a.hasOutgoing || cl.direction == "out"
		a.hasAutoSignal = a.hasAutoSignal || cl.kind == "automated"
		a.item.TotalCount++
		if r.unread != 0 {
			a.item.UnreadCount++
		}
		a.item.Starred = a.item.Starred || r.starred != 0
		a.item.HasAttachment = a.item.HasAttachment || r.hasAtt != 0
		if _, seenAcc := a.accSeen[r.accountID]; !seenAcc && r.accountID != "" {
			a.accSeen[r.accountID] = struct{}{}
			a.item.AccountIDs = append(a.item.AccountIDs, r.accountID)
			if meta, hasMeta := idx.accountByID[r.accountID]; hasMeta && meta.tag != "" {
				a.item.AccountTags = append(a.item.AccountTags, meta.tag)
			}
		}
		if cl.kind == "group" {
			for _, p := range cl.peers {
				if _, seenMem := a.memberSeen[p.peerKey]; !seenMem {
					a.memberSeen[p.peerKey] = struct{}{}
					if len(a.item.GroupAvatars) < 4 {
						a.item.GroupAvatars = append(a.item.GroupAvatars, p.badge)
					}
				}
			}
			a.item.ParticipantCount = len(a.memberSeen) + 1
		}
	}
	for _, a := range accOrder {
		a.item.Kind, a.item.ManualCategory = resolveFinalConvKind(
			a.item.PeerKey, a.item.Kind, a.contact, a.hasOutgoing, a.hasAutoSignal, idx.peerOverrides)
	}
	out := ChatConversationListDTO{
		VipPins: buildVipPins(idx, accMap),
		Items:   make([]ChatConversationItemDTO, 0, len(accOrder)),
	}
	var autoNames []string
	for _, a := range accOrder {
		switch a.item.Kind {
		case "group":
			out.GroupCount++
		case "automated":
			out.AutomatedCount++
			out.AutomatedUnread += a.item.UnreadCount
			if len(autoNames) < 3 && a.item.DisplayName != "" {
				autoNames = append(autoNames, a.item.DisplayName)
			}
		default:
			out.DirectCount++
		}
		if a.item.Kind == "direct" {
			out.Items = append(out.Items, a.item)
		}
	}
	out.AutomatedPreview = strings.Join(autoNames, " · ")
	return out, nil
}
