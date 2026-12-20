package contacts

import (
	"database/sql"
	"encoding/json"
	"strings"
)

type contactReader interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

const alternateEmailJSON = `COALESCE((SELECT json_group_array(ca.email) FROM contact_aliases ca WHERE ca.contact_id=c.id), '[]')`

func ListContacts(db *sql.DB, q ContactQuery) ([]ContactItemDTO, error) {
	return listContacts(db, q, 500)
}

func listContacts(db contactReader, q ContactQuery, limit int) ([]ContactItemDTO, error) {
	where := []string{"1=1"}
	var args []any
	kw := strings.TrimSpace(q.Keyword)
	if kw != "" {
		pat := "%" + kw + "%"
		where = append(where, "(c.name LIKE ? OR c.email LIKE ? OR c.company LIKE ? OR c.note LIKE ? OR EXISTS (SELECT 1 FROM contact_aliases ca WHERE ca.contact_id=c.id AND ca.email LIKE ?))")
		args = append(args, pat, pat, pat, pat, pat)
	}
	if q.VIPOnly {
		where = append(where, "c.is_vip = 1")
	}

	rows, err := db.Query(`
		SELECT c.id, c.name, c.email, c.company, c.title, c.phone, c.note,
		       c.source_account_id, COALESCE(a.short_tag, '通讯录'),
		       c.groups_json, c.is_vip, c.is_blocked, c.mail_count, c.last_contact_at, `+alternateEmailJSON+`
		FROM contacts c
		LEFT JOIN accounts a ON a.id = c.source_account_id
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY c.is_vip DESC, c.mail_count DESC, c.last_contact_at DESC, c.name ASC
		LIMIT ?
	`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	grpFilter := strings.TrimSpace(q.Group)
	out := make([]ContactItemDTO, 0)
	for rows.Next() {
		item, ok := scanContactRow(rows)
		if !ok {
			continue
		}
		if grpFilter != "" && grpFilter != "all" && !containsStr(item.Groups, grpFilter) {
			continue
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	canonical, err := loadCanonicalGroupNames(db)
	if err != nil {
		return nil, err
	}
	for i := range out {
		canonicalizeContactGroups(&out[i], canonical)
	}
	return out, nil
}

func SuggestRecipients(db *sql.DB, prefix string) ([]ContactItemDTO, error) {
	p := strings.TrimSpace(prefix)
	pat := "%" + p + "%"
	rows, err := db.Query(`
		SELECT c.id, c.name, c.email, c.company, c.title, c.phone, c.note,
		       c.source_account_id, COALESCE(a.short_tag, '通讯录'),
		       c.groups_json, c.is_vip, c.is_blocked, c.mail_count, c.last_contact_at, `+alternateEmailJSON+`
		FROM contacts c
		LEFT JOIN accounts a ON a.id = c.source_account_id
		WHERE c.is_blocked = 0 AND (? = '' OR c.name LIKE ? OR c.email LIKE ? OR c.company LIKE ?
			OR EXISTS (SELECT 1 FROM contact_aliases ca WHERE ca.contact_id=c.id AND ca.email LIKE ?))
		ORDER BY c.is_vip DESC, c.mail_count DESC, c.last_contact_at DESC
		LIMIT 10
	`, p, pat, pat, pat, pat)
	if err != nil {
		return nil, err
	}
	out := make([]ContactItemDTO, 0, 10)
	for rows.Next() {
		if item, ok := scanContactRow(rows); ok {
			out = append(out, item)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	canonical, err := loadCanonicalGroupNames(db)
	if err != nil {
		return nil, err
	}
	for i := range out {
		canonicalizeContactGroups(&out[i], canonical)
	}
	return out, nil
}

func DeleteContact(db *sql.DB, id string) error {
	_, err := db.Exec(`DELETE FROM contacts WHERE id = ?`, strings.TrimSpace(id))
	return err
}

func scanContactRow(rows *sql.Rows) (ContactItemDTO, bool) {
	var c ContactItemDTO
	var grpJ, aliasesJ string
	var vipInt, blkInt int
	if err := rows.Scan(
		&c.ID, &c.Name, &c.Email, &c.Company, &c.Title, &c.Phone, &c.Note,
		&c.SourceAccountID, &c.SourceTag, &grpJ, &vipInt, &blkInt, &c.MailCount, &c.LastContactAt, &aliasesJ,
	); err != nil {
		return ContactItemDTO{}, false
	}
	_ = json.Unmarshal([]byte(grpJ), &c.Groups)
	_ = json.Unmarshal([]byte(aliasesJ), &c.AlternateEmails)
	if c.Groups == nil {
		c.Groups = []string{}
	}
	c.VIP = vipInt != 0
	c.Blocked = blkInt != 0
	c.AvatarText, c.AvatarTone = deriveAvatar(c.Name, c.Email)
	c.LastContactText = formatContactTime(c.LastContactAt)
	return c, true
}

func containsStr(list []string, target string) bool {
	for _, x := range list {
		if strings.EqualFold(x, target) {
			return true
		}
	}
	return false
}
