package chatview

import (
	"database/sql"
	"sort"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailrepair"
)

type convAccum struct {
	item       ChatConversationItemDTO
	accSeen    map[string]struct{}
	memberSeen map[string]struct{}
}

func ListConversations(db *sql.DB, q ChatConversationQuery) (ChatConversationListDTO, error) {
	mailrepair.EnsureLegacyMailRepaired(db)
	idx := loadIdentityIndex(db)
	rows, err := queryCandidateMessages(db, q.AccountIDs, q.Folder, q.LabelIDs, nil)
	if err != nil {
		return ChatConversationListDTO{}, err
	}

	accMap := make(map[string]*convAccum)
	var accOrder []*convAccum

	for _, r := range rows {
		cl := classifyMessage(idx, r)
		ts := r.receivedAt
		if ts <= 0 {
			ts = r.sentAt
		}
		a, ok := accMap[cl.peerKey]
		if !ok {
			a = newConvAccum(idx, cl, r, ts)
			accMap[cl.peerKey] = a
			accOrder = append(accOrder, a)
		}
		a.item.TotalCount++
		if r.unread != 0 {
			a.item.UnreadCount++
		}
		if r.starred != 0 {
			a.item.Starred = true
		}
		if r.hasAtt != 0 {
			a.item.HasAttachment = true
		}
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

	out := ChatConversationListDTO{
		VipPins: buildVipPins(idx, accMap),
		Items:   make([]ChatConversationItemDTO, 0, len(accOrder)),
	}

	var autoNames []string
	tab := strings.ToLower(strings.TrimSpace(q.Tab))
	if tab == "" {
		tab = "direct"
	}
	kw := strings.ToLower(strings.TrimSpace(q.Keyword))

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
		if tab != "all" && a.item.Kind != tab {
			continue
		}
		if kw != "" && !matchesConvKeyword(a.item, kw) {
			continue
		}
		out.Items = append(out.Items, a.item)
	}
	out.AutomatedPreview = strings.Join(autoNames, " · ")

	if q.VipBoost {
		sort.SliceStable(out.Items, func(i, j int) bool {
			if out.Items[i].VIP != out.Items[j].VIP {
				return out.Items[i].VIP
			}
			return out.Items[i].LastMsgAtUnixMs > out.Items[j].LastMsgAtUnixMs
		})
	}
	return out, nil
}

func newConvAccum(idx *identityIndex, cl msgClassification, r rawChatMsg, ts int64) *convAccum {
	shortT, _ := formatChatTimes(ts)
	cleanParas, _, _ := mailproto.StripQuotedMailBody(r.bodyText, r.bodyHTML)
	preview := strings.TrimSpace(r.snippet)
	if len(cleanParas) > 0 {
		preview = cleanParas[0]
	}
	if cl.kind == "group" {
		normSub := mailproto.NormalizeSubject(r.subject)
		if normSub == "" {
			normSub = "多人邮件讨论"
		}
		var names []string
		for _, p := range cl.peers {
			names = append(names, p.displayName)
		}
		avTxt, avTone := deriveAvatar(normSub, cl.peerKey)
		return &convAccum{
			accSeen:    make(map[string]struct{}),
			memberSeen: make(map[string]struct{}),
			item: ChatConversationItemDTO{
				PeerKey: cl.peerKey, Kind: "group", ThreadID: r.threadID,
				DisplayName: normSub, Subtitle: strings.Join(names, "、"),
				AvatarText: avTxt, AvatarTone: avTone,
				AccountIDs: []string{}, AccountTags: []string{}, AlternateEmails: []string{},
				LatestMailID: r.id, LatestDirection: cl.direction, LatestSubject: r.subject,
				Snippet: preview, TimeText: shortT, LastMsgAtUnixMs: ts,
			},
		}
	}

	p := cl.primaryPeer
	sub := p.primaryEmail
	vip := false
	cid := ""
	if p.contact != nil {
		cid = p.contact.id
		vip = p.contact.vip
		if p.contact.company != "" {
			sub = p.contact.company
		}
	}
	return &convAccum{
		accSeen:    make(map[string]struct{}),
		memberSeen: make(map[string]struct{}),
		item: ChatConversationItemDTO{
			PeerKey: cl.peerKey, Kind: cl.kind, ContactID: cid,
			DisplayName: p.displayName, Subtitle: sub, PrimaryEmail: p.primaryEmail,
			AlternateEmails: p.altEmails, AvatarText: p.badge.AvatarText, AvatarTone: p.badge.AvatarTone,
			ParticipantCount: 2, AccountIDs: []string{}, AccountTags: []string{},
			LatestMailID: r.id, LatestDirection: cl.direction, LatestSubject: r.subject,
			Snippet: preview, TimeText: shortT, LastMsgAtUnixMs: ts, VIP: vip,
		},
	}
}

func buildVipPins(idx *identityIndex, accMap map[string]*convAccum) []ChatVipPinDTO {
	pins := make([]ChatVipPinDTO, 0, len(idx.vipContacts))
	for _, c := range idx.vipContacts {
		key := "contact:" + c.id
		avTxt, avTone := deriveAvatar(c.name, c.primaryEmail)
		unread := 0
		if a, ok := accMap[key]; ok {
			unread = a.item.UnreadCount
		}
		pins = append(pins, ChatVipPinDTO{
			PeerKey: key, ContactID: c.id, DisplayName: c.name, PrimaryEmail: c.primaryEmail,
			AvatarText: avTxt, AvatarTone: avTone, UnreadCount: unread,
		})
	}
	return pins
}

func matchesConvKeyword(it ChatConversationItemDTO, kw string) bool {
	haystack := strings.ToLower(it.DisplayName + " " + it.PrimaryEmail + " " + it.LatestSubject + " " + it.Snippet + " " + it.Subtitle + " " + strings.Join(it.AlternateEmails, " "))
	return strings.Contains(haystack, kw)
}
