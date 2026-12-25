package contacts

import (
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

func ImportVCardIntoGroup(db *sql.DB, defaultAccountID, raw, group string) (VCardImportResult, error) {
	if len(raw) > MaxVCardImportBytes || !utf8.ValidString(raw) {
		return VCardImportResult{}, apperr.New(apperr.CodeInvalidInput, "vCard 文件过大或编码无效，请拆分后导入")
	}
	raw = strings.TrimPrefix(raw, "\xef\xbb\xbf")
	tx, err := db.Begin()
	if err != nil {
		return VCardImportResult{}, err
	}
	defer tx.Rollback()
	idx, err := newGroupIndex(tx)
	if err != nil {
		return VCardImportResult{}, err
	}
	if group != "" {
		canonical, ok := idx.find(group)
		if !ok {
			return VCardImportResult{}, apperr.New(apperr.CodeInvalidInput, "分组已变更，请重新选择")
		}
		group = canonical
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	// 展开 RFC6350 折行（CRLF + 空格/Tab）
	unfolded := strings.ReplaceAll(normalized, "\n ", "")
	unfolded = strings.ReplaceAll(unfolded, "\n\t", "")
	lines := strings.Split(unfolded, "\n")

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
			if group != "" && !containsStr(cur.cats, group) {
				if len(cur.cats) >= maxVCardGroups {
					cur.invalid = true
				} else {
					cur.cats = append(cur.cats, group)
				}
			}
			if cur.invalid {
				res.Skipped++
				cur = nil
				continue
			}
			imp, upd, skp, err := upsertVCardRecord(tx, idx, defaultAccountID, *cur)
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
		params := ""
		if semi := strings.IndexByte(prop, ';'); semi > 0 {
			params = prop[semi+1:]
			prop = prop[:semi]
		}
		switch prop {
		case "FN":
			text, ok := sanitizeVCardText(unescapeVCard(val), maxVCardNameRunes, false)
			if !ok {
				cur.invalid = true
			} else if cur.fn == "" {
				cur.fn = text
			}
		case "EMAIL":
			// 部分客户端先导出空的家庭邮箱，后面才有工作邮箱。
			if cur.email == "" && val != "" {
				email, ok := normalizeImportEmail(val)
				if !ok {
					cur.invalid = true
				} else {
					cur.email = email
				}
			}
		case "ORG":
			text, ok := sanitizeVCardText(strings.Trim(unescapeVCard(val), ";"), maxVCardOrgRunes, false)
			if !ok {
				cur.invalid = true
			} else if cur.org == "" {
				cur.org = text
			}
		case "TITLE":
			text, ok := sanitizeVCardText(unescapeVCard(val), maxVCardTitleRunes, false)
			if !ok {
				cur.invalid = true
			} else if cur.title == "" {
				cur.title = text
			}
		case "TEL":
			if cur.tel == "" {
				text, ok := sanitizeVCardTel(val, hasVCardParam(params, "VALUE", "URI"))
				if !ok {
					cur.invalid = true
				} else {
					cur.tel = text
				}
			}
		case "NOTE":
			text, ok := sanitizeVCardText(unescapeVCard(val), maxVCardNoteRunes, true)
			if !ok {
				cur.invalid = true
			} else if cur.note == "" {
				cur.note = text
			}
		case "CATEGORIES":
			cats, ok := parseCategories(val, maxVCardGroups)
			if !ok {
				cur.invalid = true
			}
			for _, name := range cats {
				if containsStr(cur.cats, name) {
					continue
				}
				if len(cur.cats) >= maxVCardGroups {
					cur.invalid = true
					break
				}
				cur.cats = append(cur.cats, name)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return VCardImportResult{}, err
	}
	return res, nil
}

func ExportVCardContent(db *sql.DB, contactIDs []string) (string, error) {
	// 导出必须覆盖完整通讯录，不能受列表分页上限（500）截断。
	all, err := listContacts(db, ContactQuery{}, -1)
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
		sb.WriteString(fmt.Sprintf("EMAIL;TYPE=INTERNET:%s\r\n", escapeVCard(c.Email)))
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
			sb.WriteString(fmt.Sprintf("TEL;TYPE=CELL:%s\r\n", escapeVCard(c.Phone)))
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
