package chatview

import (
	"cmp"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

type bubbleCursor struct {
	Timestamp int64
	Received  int64
	ID        string
}

func effectiveTimestamp(m rawChatMsg) int64 {
	if m.sentAt > 0 {
		return m.sentAt
	}
	return m.receivedAt
}

func cursorFor(m rawChatMsg) bubbleCursor {
	return bubbleCursor{Timestamp: effectiveTimestamp(m), Received: m.receivedAt, ID: m.id}
}

func compareBubbleCursor(a, b bubbleCursor) int {
	if n := cmp.Compare(a.Timestamp, b.Timestamp); n != 0 {
		return n
	}
	if n := cmp.Compare(a.Received, b.Received); n != 0 {
		return n
	}
	return cmp.Compare(a.ID, b.ID)
}

func sortConversationRows(rows []rawChatMsg) {
	slices.SortFunc(rows, func(a, b rawChatMsg) int { return compareBubbleCursor(cursorFor(a), cursorFor(b)) })
}

func encodeBubbleCursor(m rawChatMsg) string {
	data, _ := json.Marshal(cursorFor(m))
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeBubbleCursor(raw string) (bubbleCursor, error) {
	var wire struct {
		Timestamp *int64
		Received  *int64
		ID        string
	}
	if len(raw) <= 8192 {
		data, err := base64.RawURLEncoding.DecodeString(raw)
		if err == nil && json.Unmarshal(data, &wire) == nil && wire.Timestamp != nil && wire.Received != nil &&
			wire.ID != "" && len(wire.ID) <= 4096 && !strings.ContainsRune(wire.ID, 0) {
			return bubbleCursor{Timestamp: *wire.Timestamp, Received: *wire.Received, ID: wire.ID}, nil
		}
	}
	return bubbleCursor{}, apperr.New(apperr.CodeInvalidInput, "无效的对话分页游标")
}

func GetConversationPage(db *sql.DB, query ChatConversationPageQuery, blockRemoteImages bool) (ChatBubblePageDTO, error) {
	var before bubbleCursor
	first := query.BeforeCursor == ""
	if !first {
		var err error
		before, err = decodeBubbleCursor(query.BeforeCursor)
		if err != nil {
			return ChatBubblePageDTO{}, err
		}
	}
	c, err := loadConversation(db, query.PeerKey, query.AccountIDs)
	if err != nil {
		return ChatBubblePageDTO{}, err
	}
	end := len(c.rows)
	if !first {
		end = sort.Search(end, func(i int) bool { return compareBubbleCursor(cursorFor(c.rows[i]), before) >= 0 })
	}
	limit := query.Limit
	if limit == 0 {
		limit = 30
	}
	start := max(0, end-max(1, min(limit, 100)))
	pageSlice := c.rows[start:end]
	atts, err := queryConversationAttachments(db, pageSlice, pageSlice)
	if err != nil {
		return ChatBubblePageDTO{}, err
	}
	return buildConversationPage(db, c, start, end, atts, first, blockRemoteImages)
}

func buildConversationPage(db *sql.DB, c conversationRows, start, end int, atts map[string][]search.AttachmentDTO, first, blockRemoteImages bool) (ChatBubblePageDTO, error) {
	rows := slices.Clone(c.rows[start:end])
	if err := loadPageBodies(db, rows); err != nil {
		return ChatBubblePageDTO{}, err
	}
	meta, err := queryOutboxMeta(db, rows)
	if err != nil {
		return ChatBubblePageDTO{}, err
	}
	out := ChatBubblePageDTO{Messages: make([]ChatBubbleDTO, len(rows)), TotalMessageCount: len(c.rows)}
	if start > 0 && len(rows) > 0 {
		out.HasMoreOlder = true
		out.NextBeforeCursor = encodeBubbleCursor(rows[0])
	}
	inlineBudget := 0
	if first {
		inlineBudget = 5
	}
	for i := len(rows) - 1; i >= 0; i-- {
		r := rows[i]
		b := buildChatBubble(c.bubbleHeader(start+i, atts), r, c.kind, blockRemoteImages, meta[r.id])
		if inlineBudget > 0 && b.PreferRichHTML {
			b.BodyHTML = renderChatBubbleHTML(r.id, r.bodyHTML, b.RemoteImagesAllowed)
			inlineBudget--
		}
		out.Messages[i] = b
	}
	return out, nil
}
