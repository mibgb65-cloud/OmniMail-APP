package chatview

import (
	"database/sql"
	"encoding/json"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/search"
	"omnimail/internal/security"
)

func buildChatBubble(
	db *sql.DB, idx *identityIndex, r rawChatMsg, cl msgClassification,
	contact *contactProfile, blockRemoteImages bool, ob outboxBubbleMeta, ccAdded []string,
) ChatBubbleDTO {
	cleanParas, trimmedLines, hasTrimmed := mailproto.StripQuotedMailBody(r.bodyText, r.bodyHTML)
	fullText := strings.TrimSpace(r.bodyText)
	if fullText == "" && r.bodyHTML != "" {
		fullText = mailproto.StripHTMLToText(r.bodyHTML)
	}
	fullParas := splitPlainLines(fullText)
	if len(cleanParas) == 0 {
		cleanParas = fullParas
	}

	var warn *search.SecurityWarningDTO
	var w search.SecurityWarningDTO
	if r.secJSON != "" && json.Unmarshal([]byte(r.secJSON), &w) == nil && w.Level != "" {
		warn = &w
	}
	allowRemote := (!blockRemoteImages || r.remAllow != 0) && (warn == nil || warn.Level != "danger")
	renderedHTML := security.RewriteLegacyColorSchemeHTML(r.bodyHTML)
	if allowRemote && renderedHTML != "" {
		renderedHTML = security.RestoreRemoteImages(renderedHTML)
	}

	badge := idx.resolveBadge(r.senderEmail, r.senderName)
	viaAlias := ""
	if cl.direction == "in" && contact != nil && !strings.EqualFold(r.senderEmail, contact.primaryEmail) {
		viaAlias = strings.ToLower(strings.TrimSpace(r.senderEmail))
	}
	ts := r.sentAt
	if ts <= 0 {
		ts = r.receivedAt
	}
	shortT, fullT := formatChatTimes(ts)
	normSub := mailproto.NormalizeSubject(r.subject)
	if normSub == "" {
		normSub = "（无主题）"
	}
	accTag := ""
	if meta, ok := idx.accountByID[r.accountID]; ok {
		accTag = meta.tag
	}

	return ChatBubbleDTO{
		ID: r.id, ThreadID: r.threadID, TopicKey: strings.ToLower(normSub),
		AccountID: r.accountID, AccountTag: accTag, Folder: r.folder, Direction: cl.direction,
		SenderName: badge.Name, SenderEmail: strings.ToLower(strings.TrimSpace(r.senderEmail)),
		ViaAliasEmail: viaAlias, AvatarText: badge.AvatarText, AvatarTone: badge.AvatarTone,
		Recipients: formatSimpleAddrs(r.toJSON), Cc: formatSimpleAddrs(r.ccJSON), CcAddedNames: ccAdded,
		Subject: r.subject, NormalizedTopic: normSub,
		CleanParagraphs: cleanParas, FullParagraphs: fullParas,
		TrimmedQuoteLines: trimmedLines, HasTrimmedQuote: hasTrimmed,
		BodyHTML: renderedHTML, HasRemoteImages: r.remImg != 0, RemoteImagesAllowed: allowRemote,
		TimeText: shortT, FullTimeText: fullT, SentAtUnixMs: ts,
		Unread: r.unread != 0, Starred: r.starred != 0,
		OutboxJobID: ob.jobID, OutboxState: ob.state, OutboxNotBeforeMs: ob.notBeforeMs, OutboxError: ob.lastErr,
		Attachments: queryBubbleAttachments(db, r.id), SecurityWarning: warn,
	}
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

func formatSimpleAddrs(rawJSON string) string {
	var list []mailproto.EmailAddress
	_ = json.Unmarshal([]byte(rawJSON), &list)
	var parts []string
	for _, a := range list {
		if strings.TrimSpace(a.Name) != "" {
			parts = append(parts, strings.TrimSpace(a.Name))
		} else if strings.TrimSpace(a.Email) != "" {
			parts = append(parts, strings.TrimSpace(a.Email))
		}
	}
	return strings.Join(parts, ", ")
}

func splitPlainLines(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(l); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func queryIDsBySQL(db *sql.DB, sqlStr string, args ...any) []string {
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}
