package chatview

import (
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	"omnimail/internal/contacts"
	"omnimail/internal/search"
)

func detectGroupSuggestion(
	db *sql.DB, idx *identityIndex, _ string, contact *contactProfile, primaryEmail string,
) *ChatGroupSuggestionDTO {
	if db == nil {
		return nil
	}
	target := strings.ToLower(strings.TrimSpace(primaryEmail))
	if contact != nil && contact.primaryEmail != "" {
		target = contact.primaryEmail
	}
	if target == "" {
		return nil
	}
	rows, err := db.Query(`
		SELECT mp2.peer_email, MAX(mp2.peer_name), COUNT(DISTINCT mp2.message_id) AS cnt, MAX(m.subject)
		FROM message_participants mp1
		JOIN message_participants mp2 ON mp1.message_id = mp2.message_id AND mp2.peer_email <> mp1.peer_email
		JOIN messages m ON m.id = mp1.message_id
		WHERE mp1.peer_email = ? AND m.folder NOT IN ('drafts','trash','spam')
		GROUP BY mp2.peer_email
		ORDER BY cnt DESC LIMIT 6
	`, target)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var members []ChatMemberBadgeDTO
	subjHint := ""
	seen := map[string]struct{}{}
	if contact != nil {
		seen["contact:"+contact.id] = struct{}{}
	} else {
		seen["email:"+target] = struct{}{}
	}

	for rows.Next() {
		var em, nm, sub string
		var cnt int
		if rows.Scan(&em, &nm, &cnt, &sub) != nil || idx.isSelf(em) || contacts.IsAutomatedAddress(em) {
			continue
		}
		k := "email:" + em
		if c, ok := idx.emailToContact[em]; ok {
			k = "contact:" + c.id
		}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		members = append(members, idx.resolveBadge(em, nm))
		if subjHint == "" && sub != "" {
			subjHint = sub
		}
		if len(members) >= 3 {
			break
		}
	}
	if len(members) == 0 {
		return nil
	}
	var names []string
	for _, m := range members {
		names = append(names, m.Name)
	}
	return &ChatGroupSuggestionDTO{
		Title:       "发起项目多人讨论",
		SubjectHint: subjHint,
		ReasonText:  "常与 " + strings.Join(names, "、") + " 在同主题邮件协作",
		Members:     members,
	}
}

func queryOutboxStates(db *sql.DB, msgs []rawChatMsg) map[string]string {
	out := make(map[string]string)
	if db == nil {
		return out
	}
	for _, m := range msgs {
		if m.folder == "outbox" || m.folder == "scheduled" {
			var st string
			if db.QueryRow(`SELECT state FROM outbox_jobs WHERE message_id = ? LIMIT 1`, m.id).Scan(&st) == nil {
				out[m.id] = st
			}
		}
	}
	return out
}

func queryBubbleAttachments(db *sql.DB, msgID string) []search.AttachmentDTO {
	if db == nil {
		return []search.AttachmentDTO{}
	}
	rows, err := db.Query(`
		SELECT id, filename, ext, size_bytes, kind, status, preview_text
		FROM attachments WHERE message_id = ? AND is_inline = 0 ORDER BY rowid ASC
	`, msgID)
	if err != nil {
		return []search.AttachmentDTO{}
	}
	defer rows.Close()
	out := make([]search.AttachmentDTO, 0)
	for rows.Next() {
		var a search.AttachmentDTO
		if rows.Scan(&a.ID, &a.Name, &a.Ext, &a.SizeBytes, &a.Kind, &a.Status, &a.PreviewSummary) == nil {
			a.SizeText = formatChatBytes(a.SizeBytes)
			if a.Status == "ready" {
				a.PreviewURL = "/omnimail-attachment/" + url.PathEscape(a.ID)
			}
			out = append(out, a)
		}
	}
	return out
}

func formatChatBytes(b int64) string {
	if b >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	}
	if b >= 1024 {
		return fmt.Sprintf("%d KB", (b+512)/1024)
	}
	return fmt.Sprintf("%d B", b)
}
