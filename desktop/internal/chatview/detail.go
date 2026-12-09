package chatview

import (
	"database/sql"
	"slices"

	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

type conversationRows struct {
	scope          conversationScope
	idx            *identityIndex
	rows           []rawChatMsg
	classes        []msgClassification
	participants   []ChatMemberBadgeDTO
	ccAdded        [][]string
	kind, category string
}

func GetConversationDetail(db *sql.DB, peerKey string, accountIDs []string, blockRemoteImages bool) (ChatConversationDetailDTO, error) {
	c, err := loadConversation(db, peerKey, accountIDs)
	if err != nil {
		return ChatConversationDetailDTO{}, err
	}
	limit := 50
	if c.kind == "automated" {
		limit = 20
	}
	start, end := max(0, len(c.rows)-limit), len(c.rows)
	atts, err := queryConversationAttachments(db, c.rows, c.rows[start:end])
	if err != nil {
		return ChatConversationDetailDTO{}, err
	}
	page, err := buildConversationPage(db, c, start, end, atts, true, blockRemoteImages)
	if err != nil {
		return ChatConversationDetailDTO{}, err
	}
	headers := make([]ChatBubbleDTO, len(c.rows))
	allIDs := make([]string, len(c.rows))
	for i := range c.rows {
		allIDs[i] = c.rows[i].id
		if i >= start {
			headers[i] = page.Messages[i-start]
		} else {
			headers[i] = c.bubbleHeader(i, atts)
		}
	}
	conv, defAccID, defReplyID := buildDetailHeader(c.idx, c.scope.key, c.kind, c.scope.contact, c.scope.primaryEmail, c.participants, headers)
	conv.ManualCategory = c.category
	var pending *ChatPendingCardDTO
	if c.kind != "automated" {
		pending = extractPendingReplyCard(db, page.Messages)
	}
	var groupSug *ChatGroupSuggestionDTO
	if c.kind == "direct" {
		groupSug = detectGroupSuggestion(db, c.idx, c.scope.key, c.scope.contact, c.scope.primaryEmail)
	}
	var company, title string
	groups := []string{}
	if contact := c.scope.contact; contact != nil {
		company, title, groups = contact.company, contact.title, contact.groups
	}
	hist := computeHistoryCompleteness(db, accountIDs, conv.AccountIDs)
	return ChatConversationDetailDTO{
		Conversation: conv, Company: company, Title: title, Groups: groups,
		Participants: c.participants, Topics: buildConversationTopics(headers), Messages: page.Messages,
		SharedAttachments: collectSharedAttachments(headers), PendingReply: pending, GroupSuggestion: groupSug,
		DefaultAccountID: defAccID, DefaultReplyMailID: defReplyID,
		HistoryIncomplete: hist.incomplete, RemoteRemaining: hist.remoteRemaining, HistoryAccountIDs: hist.accountIDs,
		HasMoreOlder: page.HasMoreOlder, NextBeforeCursor: page.NextBeforeCursor, TotalMessageCount: page.TotalMessageCount,
		AllMessageIDs: allIDs,
	}, nil
}

func loadConversation(db *sql.DB, peerKey string, accountIDs []string) (conversationRows, error) {
	if err := validateChatFilterIDs(accountIDs); err != nil {
		return conversationRows{}, err
	}
	c := conversationRows{idx: loadIdentityIndex(db), participants: make([]ChatMemberBadgeDTO, 0, 4)}
	var err error
	c.scope, err = resolveConversationScope(c.idx, peerKey)
	if err != nil {
		return c, err
	}
	c.rows, err = queryConversationRows(db, c.scope, accountIDs, false)
	if err != nil {
		return c, err
	}
	if c.scope.threadID != "" && len(c.rows) == 0 {
		var exists bool
		err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages WHERE thread_id=? AND folder<>'drafts')`,
			c.scope.threadID).Scan(&exists)
		if err != nil {
			return c, err
		}
		if !exists {
			return c, apperr.New(apperr.CodeNotFound, "未找到对应的群聊会话")
		}
	}
	// 按分页键选择最新同类副本，仍优先保留未归档副本。
	sortConversationRows(c.rows)
	slices.Reverse(c.rows)
	c.rows = dedupChatMessages(c.rows)
	baseKind := "direct"
	if c.scope.threadID != "" {
		baseKind = "group"
	} else if err := resolveMissingSignals(db, c.rows); err != nil {
		return c, err
	}
	sortConversationRows(c.rows)
	c.classes = make([]msgClassification, 0, len(c.rows))
	c.ccAdded = make([][]string, 0, len(c.rows))
	hasOutgoing, hasAutoSignal := false, false
	seen := make(map[string]struct{})
	kept := c.rows[:0]
	for _, r := range c.rows {
		cl := classifyMessage(c.idx, r)
		if baseKind != "group" && !c.scope.matchesPeer(cl) {
			continue
		}
		first := len(kept) == 0
		kept = append(kept, r)
		c.classes = append(c.classes, cl)
		var added []string
		hasOutgoing = hasOutgoing || cl.direction == "out"
		hasAutoSignal = hasAutoSignal || cl.kind == "automated"
		for _, p := range cl.peers {
			if _, ok := seen[p.peerKey]; ok {
				continue
			}
			seen[p.peerKey] = struct{}{}
			c.participants = append(c.participants, p.badge)
			if baseKind == "group" && !first {
				added = append(added, p.displayName)
			}
		}
		c.ccAdded = append(c.ccAdded, added)
	}
	c.rows = kept
	c.kind, c.category = resolveFinalConvKind(c.scope.key, baseKind, c.scope.contact, hasOutgoing, hasAutoSignal, c.idx.peerOverrides)
	return c, nil
}

func (c conversationRows) bubbleHeader(i int, atts map[string][]search.AttachmentDTO) ChatBubbleDTO {
	r := c.rows[i]
	return buildBubbleHeader(c.idx, r, c.classes[i], c.scope.contact, c.ccAdded[i], atts[r.id])
}
