package chatview

import (
	"database/sql"
	"net/url"
	"sort"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/search"
)

func legacyBenchDetail(db *sql.DB) (any, error) {
	idx := legacyBenchIdentity(db)
	rows, err := legacyBenchConversation(db, idx)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := effectiveTimestamp(rows[i].rawChatMsg), effectiveTimestamp(rows[j].rawChatMsg)
		if a != b {
			return a < b
		}
		return rows[i].receivedAt < rows[j].receivedAt
	})
	classes := make([]msgClassification, len(rows))
	hasOutgoing, hasAutoSignal := false, false
	for i, m := range rows {
		cl := legacyBenchClassify(idx, m)
		classes[i] = cl
		hasOutgoing = hasOutgoing || cl.direction == "out"
		hasAutoSignal = hasAutoSignal || cl.kind == "automated"
	}
	kind, category := resolveFinalConvKind(benchPeer, "direct", nil, hasOutgoing, hasAutoSignal, idx.peerOverrides)
	ob := make(map[string]outboxBubbleMeta)
	for _, m := range rows {
		if m.folder == "outbox" || m.folder == "scheduled" {
			var meta outboxBubbleMeta
			var draftID string
			if err := db.QueryRow(`SELECT id,draft_id,state,not_before_at,last_error FROM outbox_jobs WHERE message_id=? LIMIT 1`, m.id).
				Scan(&meta.jobID, &draftID, &meta.state, &meta.notBeforeMs, &meta.lastErr); err != nil {
				return nil, err
			}
			ob[m.id] = meta
		}
	}
	result := make([]ChatBubbleDTO, 0, len(rows))
	parts, partSeen := make([]ChatMemberBadgeDTO, 0, 4), make(map[string]bool)
	for i, m := range rows {
		cl := classes[i]
		for _, p := range cl.peers {
			if !partSeen[p.peerKey] {
				partSeen[p.peerKey] = true
				parts = append(parts, p.badge)
			}
		}
		// 旧路径即使邮件没有附件也逐条查询附件表。
		atts, err := legacyBenchAttachments(db, m.id)
		if err != nil {
			return nil, err
		}
		b := buildBubbleHeader(idx, m.rawChatMsg, cl, nil, nil, atts)
		clean, trimmed, hasTrimmed := mailproto.StripQuotedMailBody(m.bodyText, m.bodyHTML)
		fullText := strings.TrimSpace(m.bodyText)
		if fullText == "" && m.bodyHTML != "" {
			fullText = mailproto.StripHTMLToText(m.bodyHTML)
		}
		b.CleanParagraphs = normalizeBubbleParas(clean)
		b.FullParagraphs = normalizeBubbleParas(splitPlainLines(fullText))
		if len(b.CleanParagraphs) == 0 {
			b.CleanParagraphs = b.FullParagraphs
		}
		b.TrimmedQuoteLines, b.HasTrimmedQuote = trimmed, hasTrimmed
		b.Recipients, b.Cc = formatSimpleAddrs(m.toJSON), formatSimpleAddrs(m.ccJSON)
		b.SecurityWarning = parseBubbleWarning(m.secJSON)
		b.HasRemoteImages = m.remImg != 0
		b.RemoteImagesAllowed = chatAllowsRemote(true, m.remAllow != 0, b.SecurityWarning)
		b.BodyHTML = renderChatBubbleHTML(m.id, m.bodyHTML, b.RemoteImagesAllowed)
		b.PreferRichHTML = b.Direction == "in" && shouldPreferRichHTML(b.BodyHTML, clean, b.HasRemoteImages, kind, false, false)
		meta := ob[m.id]
		b.OutboxJobID, b.OutboxState, b.OutboxNotBeforeMs, b.OutboxError = meta.jobID, meta.state, meta.notBeforeMs, meta.lastErr
		result = append(result, b)
	}
	h, acc, reply := buildDetailHeader(idx, benchPeer, kind, nil, "active@example.test", parts, result)
	h.ManualCategory = category
	hist, err := legacyBenchHistory(db, h.AccountIDs)
	if err != nil {
		return nil, err
	}
	return ChatConversationDetailDTO{Conversation: h, DefaultAccountID: acc, DefaultReplyMailID: reply, Groups: []string{},
		Participants: parts, HistoryIncomplete: hist.incomplete, RemoteRemaining: hist.remoteRemaining, HistoryAccountIDs: hist.accountIDs,
		Messages: result, Topics: buildConversationTopics(result), SharedAttachments: collectSharedAttachments(result),
		PendingReply: extractPendingReplyCard(db, result), GroupSuggestion: detectGroupSuggestion(db, idx, benchPeer, nil, "active@example.test")}, nil
}

func legacyBenchHistory(db *sql.DB, accounts []string) (historyCompleteness, error) {
	if len(accounts) == 0 {
		return historyCompleteness{}, nil
	}
	args := make([]any, len(accounts))
	for i, id := range accounts {
		args[i] = id
	}
	rows, err := db.Query(`SELECT rm.account_id,rm.total_count,rm.oldest_uid,rm.history_exhausted,
		(SELECT COUNT(1) FROM messages m WHERE m.remote_mailbox_id=rm.id)
		FROM remote_mailboxes rm WHERE rm.local_folder IN ('inbox','sent','archive')
		AND rm.account_id IN (?`+strings.Repeat(",?", len(args)-1)+`)`, args...)
	if err != nil {
		return historyCompleteness{}, err
	}
	defer rows.Close()
	var out historyCompleteness
	seen := make(map[string]bool)
	for rows.Next() {
		var id string
		var total, oldest, exhausted, local int
		if err := rows.Scan(&id, &total, &oldest, &exhausted, &local); err != nil {
			return out, err
		}
		if exhausted == 0 && total > 0 && (oldest > 1 || total > local) {
			out.incomplete = true
			out.remoteRemaining += max(0, total-local)
			if !seen[id] {
				seen[id] = true
				out.accountIDs = append(out.accountIDs, id)
			}
		}
	}
	return out, rows.Err()
}

func legacyBenchAttachments(db *sql.DB, id string) ([]search.AttachmentDTO, error) {
	rows, err := db.Query(`SELECT id,filename,ext,size_bytes,kind,status,preview_text FROM attachments
		WHERE message_id=? AND is_inline=0 ORDER BY rowid`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	atts := make([]search.AttachmentDTO, 0)
	for rows.Next() {
		var a search.AttachmentDTO
		if err := rows.Scan(&a.ID, &a.Name, &a.Ext, &a.SizeBytes, &a.Kind, &a.Status, &a.PreviewSummary); err != nil {
			return nil, err
		}
		a.SizeText = formatChatBytes(a.SizeBytes)
		if a.Status == "ready" {
			a.PreviewURL = "/omnimail-attachment/" + url.PathEscape(a.ID)
		}
		atts = append(atts, a)
	}
	return atts, rows.Err()
}
