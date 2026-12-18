package contacts

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

func ImportVCardContent(db *sql.DB, defaultAccountID, raw string) (VCardImportResult, error) {
	return ImportVCardIntoGroup(db, defaultAccountID, raw, "")
}

func ImportVCardIntoGroup(db *sql.DB, defaultAccountID, raw, group string) (VCardImportResult, error) {
	tx, err := db.Begin()
	if err != nil {
		return VCardImportResult{}, err
	}
	defer tx.Rollback()
	if group != "" {
		if err := requireGroup(tx, group); err != nil {
			return VCardImportResult{}, err
		}
	}
	// 展开 RFC6350 折行（CRLF + 空格/Tab）
	unfolded := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n ", ""), "\n ", "")
	unfolded = strings.ReplaceAll(strings.ReplaceAll(unfolded, "\r\n\t", ""), "\n\t", "")
	lines := strings.Split(strings.ReplaceAll(unfolded, "\r\n", "\n"), "\n")

	var res VCardImportResult

	var cur *vcardRec

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		upper := strings.ToUpper(trimmed)
		if upper == "BEGIN:VCARD" {
			cur = &vcardRec{}
			continue
		}
		if upper == "END:VCARD" && cur != nil {
			if group != "" && !slices.Contains(cur.cats, group) {
				cur.cats = append(cur.cats, group)
			}
			imp, upd, skp, err := upsertVCardRecord(tx, defaultAccountID, *cur)
			if err != nil {
				return VCardImportResult{}, err
			}
			res.Imported += imp
			res.Updated += upd
			res.Skipped += skp
			cur = nil
			continue
		}
		if cur == nil {
			continue
		}
		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 {
			continue
		}
		prop, val := strings.ToUpper(trimmed[:colon]), strings.TrimSpace(trimmed[colon+1:])
		if semi := strings.IndexByte(prop, ';'); semi > 0 {
			prop = prop[:semi]
		}
		switch prop {
		case "FN":
			cur.fn = unescapeVCard(val)
		case "EMAIL":
			if cur.email == "" && strings.Contains(val, "@") {
				cur.email = strings.ToLower(val)
			}
		case "ORG":
			cur.org = strings.Trim(unescapeVCard(val), ";")
		case "TITLE":
			cur.title = unescapeVCard(val)
		case "TEL":
			if cur.tel == "" {
				cur.tel = val
			}
		case "NOTE":
			cur.note = unescapeVCard(val)
		case "CATEGORIES":
			cur.cats = append(cur.cats, parseCategories(val)...)
		}
	}
	if err := tx.Commit(); err != nil {
		return VCardImportResult{}, err
	}
	return res, nil
}

func ExportVCardContent(db *sql.DB, contactIDs []string) (string, error) {
	all, err := ListContacts(db, ContactQuery{})
	if err != nil {
		return "", err
	}
	idFilter := make(map[string]bool, len(contactIDs))
	for _, id := range contactIDs {
		idFilter[id] = true
	}
	var sb strings.Builder
	for _, c := range all {
		if len(idFilter) > 0 && !idFilter[c.ID] {
			continue
		}
		sb.WriteString("BEGIN:VCARD\r\nVERSION:3.0\r\n")
		sb.WriteString(fmt.Sprintf("FN:%s\r\n", escapeVCard(c.Name)))
		sb.WriteString(fmt.Sprintf("EMAIL;TYPE=INTERNET:%s\r\n", c.Email))
		for _, email := range c.AlternateEmails {
			sb.WriteString(fmt.Sprintf("EMAIL;TYPE=INTERNET:%s\r\n", escapeVCard(email)))
		}
		if c.Company != "" {
			sb.WriteString(fmt.Sprintf("ORG:%s\r\n", escapeVCard(c.Company)))
		}
		if c.Title != "" {
			sb.WriteString(fmt.Sprintf("TITLE:%s\r\n", escapeVCard(c.Title)))
		}
		if c.Phone != "" {
			sb.WriteString(fmt.Sprintf("TEL;TYPE=CELL:%s\r\n", c.Phone))
		}
		if c.Note != "" {
			sb.WriteString(fmt.Sprintf("NOTE:%s\r\n", escapeVCard(c.Note)))
		}
		if len(c.Groups) > 0 {
			sb.WriteString(fmt.Sprintf("CATEGORIES:%s\r\n", formatCategories(c.Groups)))
		}
		sb.WriteString("END:VCARD\r\n")
	}
	return sb.String(), nil
}

func unescapeVCard(s string) string {
	return strings.NewReplacer(`\n`, "\n", `\,`, ",", `\;`, ";", `\\`, `\`).Replace(s)
}

func escapeVCard(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, ",", `\,`, ";", `\;`).Replace(s)
}
