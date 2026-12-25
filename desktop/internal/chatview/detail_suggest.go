package chatview

import (
	"database/sql"
	"strings"

	"omnimail/internal/contacts"
)

type outboxBubbleMeta struct {
	jobID       string
	state       string
	notBeforeMs int64
	lastErr     string
}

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
		ReasonText:  "常与 " + strings.Join(names, "、") + " 在同一主题邮件中协作",
		Members:     members,
	}
}
