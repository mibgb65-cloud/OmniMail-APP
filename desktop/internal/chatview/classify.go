package chatview

import (
	"encoding/json"
	"strings"

	"omnimail/internal/mailproto"
)

type rawChatMsg struct {
	meetingJSON string
	id          string
	accountID   string
	threadID    string
	rfcMsgID    string
	folder      string
	senderName  string
	senderEmail string
	toJSON      string
	ccJSON      string
	subject     string
	snippet     string
	bodyText    string
	bodyHTML    string
	secJSON     string
	preview     string
	digestVer   int
	autoSignal  bool
	richLayout  bool
	sentAt      int64
	receivedAt  int64
	unread      int
	starred     int
	hasAtt      int
	remImg      int
	remAllow    int
}

type peerIdentity struct {
	peerKey      string
	displayName  string
	primaryEmail string
	altEmails    []string
	contact      *contactProfile
	badge        ChatMemberBadgeDTO
}

type msgClassification struct {
	peerKey     string
	kind        string
	direction   string
	peers       []peerIdentity
	primaryPeer *peerIdentity
}

func classifyMessage(idx *identityIndex, m rawChatMsg) msgClassification {
	sEmail := strings.ToLower(strings.TrimSpace(m.senderEmail))
	direction := "in"
	if m.folder == "sent" || m.folder == "outbox" || m.folder == "scheduled" || idx.isSelf(sEmail) {
		direction = "out"
	}

	var addrList []mailproto.EmailAddress
	if sEmail != "" {
		addrList = append(addrList, mailproto.EmailAddress{Name: m.senderName, Email: sEmail})
	}
	var toAddrs, ccAddrs []mailproto.EmailAddress
	_ = json.Unmarshal([]byte(m.toJSON), &toAddrs)
	_ = json.Unmarshal([]byte(m.ccJSON), &ccAddrs)
	addrList = append(addrList, toAddrs...)
	addrList = append(addrList, ccAddrs...)

	seen := make(map[string]struct{})
	var extPeers []peerIdentity
	for _, a := range addrList {
		em := strings.ToLower(strings.TrimSpace(a.Email))
		if em == "" || !strings.Contains(em, "@") || idx.isSelf(em) {
			continue
		}
		if c, ok := idx.emailToContact[em]; ok {
			key := "contact:" + c.id
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			extPeers = append(extPeers, peerIdentity{
				peerKey: key, displayName: c.name, primaryEmail: c.primaryEmail,
				altEmails: c.aliases, contact: c, badge: idx.resolveBadge(c.primaryEmail, c.name),
			})
			continue
		}
		key := "email:" + em
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		badge := idx.resolveBadge(em, a.Name)
		extPeers = append(extPeers, peerIdentity{
			peerKey: key, displayName: badge.Name, primaryEmail: em, altEmails: []string{}, badge: badge,
		})
	}

	autoSig := m.autoSignal
	if len(extPeers) >= 2 && !autoSig {
		tid := strings.TrimSpace(m.threadID)
		if tid == "" {
			tid = m.id
		}
		return msgClassification{peerKey: "group:" + tid, kind: "group", direction: direction, peers: extPeers}
	}

	if len(extPeers) >= 1 {
		p := extPeers[0]
		kind := "direct"
		if direction == "in" && autoSig && (p.contact == nil || (!p.contact.vip && !p.contact.userEdited)) {
			kind = "automated"
		}
		return msgClassification{peerKey: p.peerKey, kind: kind, direction: direction, peers: extPeers, primaryPeer: &p}
	}

	fallback := sEmail
	if fallback == "" {
		fallback = "self"
	}
	badge := idx.resolveBadge(fallback, m.senderName)
	p := peerIdentity{peerKey: "email:" + fallback, displayName: badge.Name, primaryEmail: fallback, altEmails: []string{}, badge: badge}
	return msgClassification{peerKey: p.peerKey, kind: "direct", direction: direction, peers: []peerIdentity{p}, primaryPeer: &p}
}

func buildVipPins(idx *identityIndex, accMap map[string]*convAccum) []ChatVipPinDTO {
	pins := make([]ChatVipPinDTO, 0, len(idx.vipContacts))
	for _, c := range idx.vipContacts {
		key := "contact:" + c.id
		unread := 0
		if a, ok := accMap[key]; ok {
			unread = a.item.UnreadCount
		}
		avTxt, avTone := deriveAvatar(c.name, c.primaryEmail)
		pins = append(pins, ChatVipPinDTO{
			PeerKey: key, ContactID: c.id, DisplayName: c.name, PrimaryEmail: c.primaryEmail,
			AvatarText: avTxt, AvatarTone: avTone, UnreadCount: unread,
		})
	}
	return pins
}

func matchesConvTab(kind, tab string) bool {
	switch tab {
	case "", "all":
		return true
	case "people":
		return kind != "automated"
	default:
		return kind == tab
	}
}

func matchesConvKeyword(it ChatConversationItemDTO, kw string) bool {
	fields := append([]string{it.DisplayName, it.PrimaryEmail, it.Subtitle, it.LatestSubject, it.Snippet}, it.AlternateEmails...)
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), kw) {
			return true
		}
	}
	return false
}
