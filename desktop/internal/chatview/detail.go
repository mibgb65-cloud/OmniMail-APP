package chatview

import (
	"database/sql"
	"sort"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailrepair"
)

func GetConversationDetail(db *sql.DB, peerKey string, accountIDs []string, blockRemoteImages bool) (ChatConversationDetailDTO, error) {
	mailrepair.EnsureLegacyMailRepaired(db)
	idx := loadIdentityIndex(db)
	rawMsgs, baseKind, contact, primaryEmail, err := loadConversationRawMessages(db, idx, peerKey, accountIDs)
	if err != nil {
		return ChatConversationDetailDTO{}, err
	}

	sort.SliceStable(rawMsgs, func(i, j int) bool {
		ti, tj := rawMsgs[i].sentAt, rawMsgs[j].sentAt
		if ti <= 0 {
			ti = rawMsgs[i].receivedAt
		}
		if tj <= 0 {
			tj = rawMsgs[j].receivedAt
		}
		if ti != tj {
			return ti < tj
		}
		return rawMsgs[i].receivedAt < rawMsgs[j].receivedAt
	})

	hasOutgoing, hasAutoSignal := false, baseKind == "automated"
	clsList := make([]msgClassification, len(rawMsgs))
	for i, r := range rawMsgs {
		cl := classifyMessage(idx, r)
		clsList[i] = cl
		if cl.direction == "out" {
			hasOutgoing = true
		}
		if cl.kind == "automated" {
			hasAutoSignal = true
		}
	}
	kind, manualCat := resolveFinalConvKind(
		strings.TrimSpace(peerKey), baseKind, contact, hasOutgoing, hasAutoSignal, idx.peerOverrides,
	)

	outboxMeta := queryOutboxMeta(db, rawMsgs)
	seenGroupMembers := make(map[string]struct{})
	partBadges := make([]ChatMemberBadgeDTO, 0, 4)
	partSeen := make(map[string]struct{})
	bubbles := make([]ChatBubbleDTO, 0, len(rawMsgs))

	for idxPos, r := range rawMsgs {
		cl := clsList[idxPos]
		var ccAdded []string
		for _, p := range cl.peers {
			if _, ok := partSeen[p.peerKey]; !ok {
				partSeen[p.peerKey] = struct{}{}
				partBadges = append(partBadges, p.badge)
			}
			if kind == "group" {
				if _, seenBefore := seenGroupMembers[p.peerKey]; !seenBefore {
					seenGroupMembers[p.peerKey] = struct{}{}
					if idxPos > 0 {
						ccAdded = append(ccAdded, p.displayName)
					}
				}
			}
		}
		bubbles = append(bubbles, buildChatBubble(db, idx, r, cl, kind, contact, blockRemoteImages, outboxMeta[r.id], ccAdded))
	}

	conv, defAccID, defReplyID := buildDetailHeader(idx, peerKey, kind, contact, primaryEmail, partBadges, bubbles)
	conv.ManualCategory = manualCat
	topics := buildConversationTopics(bubbles)
	sharedAtts := collectSharedAttachments(bubbles)
	var pending *ChatPendingCardDTO
	if kind != "automated" {
		pending = extractPendingReplyCard(db, bubbles)
	}
	var groupSug *ChatGroupSuggestionDTO
	if kind == "direct" {
		groupSug = detectGroupSuggestion(db, idx, peerKey, contact, primaryEmail)
	}

	var company, title string
	groups := []string{}
	if contact != nil {
		company, title, groups = contact.company, contact.title, contact.groups
	}

	hist := computeHistoryCompleteness(db, accountIDs, conv.AccountIDs)
	return ChatConversationDetailDTO{
		Conversation:       conv,
		Company:            company,
		Title:              title,
		Groups:             groups,
		Participants:       partBadges,
		Topics:             topics,
		Messages:           bubbles,
		SharedAttachments:  sharedAtts,
		PendingReply:       pending,
		GroupSuggestion:    groupSug,
		DefaultAccountID:   defAccID,
		DefaultReplyMailID: defReplyID,
		HistoryIncomplete:  hist.incomplete,
		RemoteRemaining:    hist.remoteRemaining,
		HistoryAccountIDs:  hist.accountIDs,
	}, nil
}

func loadConversationRawMessages(
	db *sql.DB, idx *identityIndex, peerKey string, accountIDs []string,
) ([]rawChatMsg, string, *contactProfile, string, error) {
	key := strings.TrimSpace(peerKey)
	if strings.HasPrefix(key, "group:") {
		tid := strings.TrimPrefix(key, "group:")
		ids := queryIDsBySQL(db, `SELECT id FROM messages WHERE thread_id = ? AND folder <> 'drafts'`, tid)
		if len(ids) == 0 {
			return nil, "", nil, "", apperr.New(apperr.CodeNotFound, "未找到对应的群聊会话")
		}
		msgs, err := queryCandidateMessages(db, accountIDs, "", nil, ids)
		return msgs, "group", nil, "", err
	}

	var emails []string
	var contact *contactProfile
	var primaryEmail string
	if strings.HasPrefix(key, "contact:") {
		cid := strings.TrimPrefix(key, "contact:")
		contact = idx.contactByID[cid]
		if contact == nil {
			return nil, "", nil, "", apperr.New(apperr.CodeNotFound, "未找到对应的联系人对话")
		}
		primaryEmail = contact.primaryEmail
		emails = append(append(emails, contact.primaryEmail), contact.aliases...)
	} else if strings.HasPrefix(key, "email:") {
		primaryEmail = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(key, "email:")))
		if c, ok := idx.emailToContact[primaryEmail]; ok {
			contact = c
			primaryEmail = c.primaryEmail
			emails = append(append(emails, c.primaryEmail), c.aliases...)
		} else if primaryEmail != "" {
			emails = []string{primaryEmail}
		}
	}
	if len(emails) == 0 {
		return nil, "", nil, "", apperr.New(apperr.CodeInvalidInput, "无效的对话标识")
	}

	ph := strings.TrimRight(strings.Repeat("?,", len(emails)), ",")
	args := make([]any, 0, len(emails))
	for _, em := range emails {
		args = append(args, strings.ToLower(strings.TrimSpace(em)))
	}
	ids := queryIDsBySQL(db, `SELECT DISTINCT message_id FROM message_participants WHERE peer_email IN (`+ph+`)`, args...)
	if len(ids) == 0 {
		return []rawChatMsg{}, "direct", contact, primaryEmail, nil
	}
	candidates, err := queryCandidateMessages(db, accountIDs, "", nil, ids)
	if err != nil {
		return nil, "", nil, "", err
	}
	var filtered []rawChatMsg
	kind := "direct"
	for _, m := range candidates {
		cl := classifyMessage(idx, m)
		if cl.kind == "group" {
			continue
		}
		if cl.kind == "automated" {
			kind = "automated"
		}
		filtered = append(filtered, m)
	}
	return filtered, kind, contact, primaryEmail, nil
}
