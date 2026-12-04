package chatview

import (
	"encoding/json"
	"slices"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/search"
)

func buildChatBubble(
	base ChatBubbleDTO, r rawChatMsg, convKind string,
	blockRemoteImages bool, ob outboxBubbleMeta,
) ChatBubbleDTO {
	fullText := strings.TrimSpace(r.bodyText)
	quoteHTML := r.bodyHTML
	if fullText != "" {
		// 纯文本一旦存在，引用识别不使用 HTML，避免对长 HTML 做无效的转文本。
		quoteHTML = ""
	}
	rawCleanParas, trimmedLines, hasTrimmed := mailproto.StripQuotedMailBody(fullText, quoteHTML)
	if fullText == "" && r.bodyHTML != "" {
		fullText = mailproto.StripHTMLToText(r.bodyHTML)
	}
	fullParas := normalizeBubbleParas(splitPlainLines(fullText))
	cleanParas := normalizeBubbleParas(rawCleanParas)
	if len(cleanParas) == 0 {
		cleanParas = fullParas
	}
	base.CleanParagraphs = cleanParas
	if !slices.Equal(cleanParas, fullParas) {
		base.FullParagraphs = fullParas
	}
	base.TrimmedQuoteLines, base.HasTrimmedQuote = trimmedLines, hasTrimmed
	base.Recipients, base.Cc = formatSimpleAddrs(r.toJSON), formatSimpleAddrs(r.ccJSON)
	base.SecurityWarning = parseBubbleWarning(r.secJSON)
	if r.meetingJSON != "" {
		var invite search.MeetingInviteDTO
		if json.Unmarshal([]byte(r.meetingJSON), &invite) == nil && invite.Title != "" {
			base.MeetingInvite = &invite
		}
	}
	base.HasRemoteImages = r.remImg != 0
	base.RemoteImagesAllowed = chatAllowsRemote(blockRemoteImages, r.remAllow != 0, base.SecurityWarning)
	base.HasBodyHTML = strings.TrimSpace(r.bodyHTML) != ""
	base.PreferRichHTML = base.Direction == "in" &&
		shouldPreferRichHTML(r.bodyHTML, rawCleanParas, r.remImg != 0, convKind, r.hasCurrentDigest(), r.richLayout)
	base.OutboxJobID, base.OutboxState, base.OutboxNotBeforeMs, base.OutboxError = ob.jobID, ob.state, ob.notBeforeMs, ob.lastErr
	return base
}

func buildBubbleHeader(idx *identityIndex, r rawChatMsg, cl msgClassification, contact *contactProfile, ccAdded []string, atts []search.AttachmentDTO) ChatBubbleDTO {
	badge := idx.resolveBadge(r.senderEmail, r.senderName)
	viaAlias := ""
	if cl.direction == "in" && contact != nil && !strings.EqualFold(r.senderEmail, contact.primaryEmail) {
		viaAlias = strings.ToLower(strings.TrimSpace(r.senderEmail))
	}
	ts := effectiveTimestamp(r)
	shortT, fullT := formatChatTimes(ts)
	normSub := mailproto.NormalizeSubject(r.subject)
	if normSub == "" {
		normSub = "（无主题）"
	}
	accTag := ""
	if meta, ok := idx.accountByID[r.accountID]; ok {
		accTag = meta.tag
	}

	if atts == nil {
		atts = []search.AttachmentDTO{}
	}
	return ChatBubbleDTO{
		ID: r.id, ThreadID: r.threadID, TopicKey: strings.ToLower(normSub),
		AccountID: r.accountID, AccountTag: accTag, Folder: r.folder, Direction: cl.direction,
		SenderName: badge.Name, SenderEmail: strings.ToLower(strings.TrimSpace(r.senderEmail)),
		ViaAliasEmail: viaAlias, AvatarText: badge.AvatarText, AvatarTone: badge.AvatarTone,
		CcAddedNames: ccAdded,
		Subject:      r.subject, NormalizedTopic: normSub,
		TimeText: shortT, FullTimeText: fullT, SentAtUnixMs: ts,
		Unread: r.unread != 0, Starred: r.starred != 0,
		Attachments: atts,
	}
}

func normalizeBubbleParas(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		c := mailsignal.CleanChatParagraphLine(l)
		if c == "" {
			continue
		}
		if len(out) > 0 && out[len(out)-1] == c {
			continue
		}
		out = append(out, c)
	}
	return out
}

func buildDetailHeader(
	idx *identityIndex, peerKey, kind string, contact *contactProfile,
	primaryEmail string, parts []ChatMemberBadgeDTO, bubbles []ChatBubbleDTO,
) (ChatConversationItemDTO, string, string) {
	item := ChatConversationItemDTO{
		PeerKey: strings.TrimSpace(peerKey), Kind: kind,
		PrimaryEmail: primaryEmail, AlternateEmails: []string{},
		AccountIDs: []string{}, AccountTags: []string{},
		ParticipantCount: max(2, len(parts)+1),
	}
	if contact != nil {
		item.ContactID = contact.id
		item.DisplayName = contact.name
		item.Subtitle = contact.company
		item.AlternateEmails = contact.aliases
		item.VIP = contact.vip
		item.AvatarText, item.AvatarTone = deriveAvatar(contact.name, contact.primaryEmail)
	} else if kind == "group" {
		item.ThreadID = strings.TrimPrefix(strings.TrimSpace(peerKey), "group:")
		if len(bubbles) > 0 {
			item.DisplayName = bubbles[len(bubbles)-1].NormalizedTopic
		}
		var names []string
		for _, p := range parts {
			names = append(names, p.Name)
			if len(item.GroupAvatars) < 4 {
				item.GroupAvatars = append(item.GroupAvatars, p)
			}
		}
		item.Subtitle = strings.Join(names, "、")
		item.AvatarText, item.AvatarTone = deriveAvatar(item.DisplayName, peerKey)
	} else {
		b := idx.resolveBadge(primaryEmail, "")
		item.DisplayName, item.Subtitle = b.Name, primaryEmail
		item.AvatarText, item.AvatarTone = b.AvatarText, b.AvatarTone
	}

	accSeen := make(map[string]struct{})
	defAccID, defReplyID := "", ""
	for _, m := range bubbles {
		item.TotalCount++
		if m.Unread {
			item.UnreadCount++
		}
		if m.Starred {
			item.Starred = true
		}
		if len(m.Attachments) > 0 {
			item.HasAttachment = true
		}
		if _, ok := accSeen[m.AccountID]; !ok && m.AccountID != "" {
			accSeen[m.AccountID] = struct{}{}
			item.AccountIDs = append(item.AccountIDs, m.AccountID)
			if m.AccountTag != "" {
				item.AccountTags = append(item.AccountTags, m.AccountTag)
			}
		}
		item.LatestMailID, item.LatestDirection, item.LatestSubject = m.ID, m.Direction, m.Subject
		item.TimeText, item.LastMsgAtUnixMs = m.TimeText, m.SentAtUnixMs
		if len(m.CleanParagraphs) > 0 {
			item.Snippet = m.CleanParagraphs[0]
		}
		defAccID, defReplyID = m.AccountID, m.ID
	}
	if defAccID == "" {
		for id := range idx.accountByID {
			defAccID = id
			break
		}
	}
	return item, defAccID, defReplyID
}
