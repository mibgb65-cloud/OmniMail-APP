package chatview

import (
	"database/sql"
	"sort"
	"strings"

	"omnimail/internal/mailproto"
)

type convAccum struct {
	item          ChatConversationItemDTO
	contact       *contactProfile
	hasOutgoing   bool
	hasAutoSignal bool
	accSeen       map[string]struct{}
	memberSeen    map[string]struct{}
	needsPreview  bool
}

func ListConversations(db *sql.DB, q ChatConversationQuery) (ChatConversationListDTO, error) {
	idx := loadIdentityIndex(db)
	rows, err := queryCandidateMessages(db, q.AccountIDs, q.Folder, q.LabelIDs)
	if err != nil {
		return ChatConversationListDTO{}, err
	}

	accMap := make(map[string]*convAccum)
	var accOrder []*convAccum
	var missingPreviews []string

	for _, r := range rows {
		cl := classifyMessage(idx, r)
		ts := r.receivedAt
		if ts <= 0 {
			ts = r.sentAt
		}
		a, ok := accMap[cl.peerKey]
		if !ok {
			a = newConvAccum(cl, r, ts)
			accMap[cl.peerKey] = a
			accOrder = append(accOrder, a)
		}
		if !ok {
			a.needsPreview = !r.hasCurrentDigest()
		} else if ts > a.item.LastMsgAtUnixMs {
			a.item.LatestMailID, a.item.LatestDirection, a.item.LatestSubject = r.id, cl.direction, r.subject
			a.item.TimeText, _ = formatChatTimes(ts)
			a.item.LastMsgAtUnixMs, a.item.Snippet = ts, r.preview
			a.needsPreview = !r.hasCurrentDigest()
		}
		if cl.direction == "out" {
			a.hasOutgoing = true
		}
		if cl.kind == "automated" {
			a.hasAutoSignal = true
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

	for _, a := range accOrder {
		if a.needsPreview {
			missingPreviews = append(missingPreviews, a.item.LatestMailID)
		}
	}
	previews, err := loadMissingPreviews(db, missingPreviews)
	if err != nil {
		return ChatConversationListDTO{}, err
	}
	for _, a := range accOrder {
		if preview, ok := previews[a.item.LatestMailID]; ok {
			a.item.Snippet = preview
		}
		a.item.Kind, a.item.ManualCategory = resolveFinalConvKind(
			a.item.PeerKey, a.item.Kind, a.contact, a.hasOutgoing, a.hasAutoSignal, idx.peerOverrides,
		)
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

func newConvAccum(cl msgClassification, r rawChatMsg, ts int64) *convAccum {
	shortT, _ := formatChatTimes(ts)
	preview := r.preview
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
			accSeen: make(map[string]struct{}), memberSeen: make(map[string]struct{}),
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
	sub, cid, vip := p.primaryEmail, "", false
	if p.contact != nil {
		cid, vip = p.contact.id, p.contact.vip
		if p.contact.company != "" {
			sub = p.contact.company
		}
	}
	return &convAccum{
		contact: p.contact, accSeen: make(map[string]struct{}), memberSeen: make(map[string]struct{}),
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
