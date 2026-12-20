package contacts

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

type vcardRec struct {
	fn, email, org, title, tel, note string
	cats                             []string
	invalid                          bool
}

func parseCategories(value string, limit int) ([]string, bool) {
	var names []string
	start := 0
	escaped := false
	for i, r := range value + "," {
		if r == ',' && !escaped || i == len(value) {
			name := strings.TrimSpace(unescapeVCard(value[start:i]))
			if validGroupName(name) && !containsStr(names, name) {
				if len(names) >= limit {
					return names, false
				}
				names = append(names, name)
			}
			start = i + 1
		}
		escaped = r == '\\' && !escaped
	}
	return names, true
}

func formatCategories(names []string) string {
	values := make([]string, len(names))
	for i, name := range names {
		values[i] = escapeVCard(name)
	}
	return strings.Join(values, ",")
}

func upsertVCardRecord(db *sql.Tx, idx *groupIndex, accID string, r vcardRec) (int, int, int, error) {
	email, ok := normalizeImportEmail(r.email)
	if !ok || r.invalid {
		return 0, 0, 1, nil
	}
	r.email = email
	cats := make([]string, 0, len(r.cats))
	for _, name := range r.cats {
		canonical, err := idx.ensure(name)
		if err != nil {
			return 0, 0, 0, err
		}
		if !containsStr(cats, canonical) {
			cats = append(cats, canonical)
		}
	}
	r.cats = cats
	name := strings.TrimSpace(r.fn)
	if name == "" {
		name = r.email[:strings.IndexByte(r.email, '@')]
	}
	nowMs := time.Now().UnixMilli()
	var existID, existComp, existTitle, existPhone, existNote, raw string
	err := db.QueryRow(`SELECT id, company, title, phone, note, groups_json FROM contacts
		WHERE email=? OR id=(SELECT contact_id FROM contact_aliases WHERE email=?)`, r.email, r.email).
		Scan(&existID, &existComp, &existTitle, &existPhone, &existNote, &raw)
	if err == sql.ErrNoRows {
		sum := sha256.Sum256([]byte(r.email))
		id := "cnt-" + hex.EncodeToString(sum[:8])
		grpJ, _ := json.Marshal(r.cats)
		if r.cats == nil {
			grpJ = []byte("[]")
		}
		res, err := db.Exec(`
			INSERT INTO contacts(id, name, email, company, title, phone, note, source_account_id, groups_json, user_edited, updated_at)
			SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ? WHERE NOT EXISTS (SELECT 1 FROM contact_aliases WHERE email=?)
			ON CONFLICT(email) DO NOTHING
		`, id, name, r.email, r.org, r.title, r.tel, r.note, accID, string(grpJ), nowMs, r.email)
		if err != nil {
			return 0, 0, 0, err
		}
		count, err := res.RowsAffected()
		if err != nil {
			return 0, 0, 0, err
		}
		if count == 0 {
			return 0, 0, 1, nil
		}
		return 1, 0, 0, nil
	}
	if err != nil {
		return 0, 0, 0, err
	}
	// 仅补充空白字段，绝不覆盖用户已有备注
	nextComp, nextTitle, nextPhone, nextNote := existComp, existTitle, existPhone, existNote
	var groups []string
	if err := json.Unmarshal([]byte(raw), &groups); err != nil {
		return 0, 0, 0, err
	}
	originalGroups := append([]string{}, groups...)
	groups, err = idx.canonicalList(groups)
	if err != nil {
		return 0, 0, 0, err
	}
	changed := !slices.Equal(originalGroups, groups)
	for _, name := range r.cats {
		if !containsStr(groups, name) {
			groups = append(groups, name)
			changed = true
		}
	}
	if nextComp == "" && r.org != "" {
		nextComp, changed = r.org, true
	}
	if nextTitle == "" && r.title != "" {
		nextTitle, changed = r.title, true
	}
	if nextPhone == "" && r.tel != "" {
		nextPhone, changed = r.tel, true
	}
	if nextNote == "" && r.note != "" {
		nextNote, changed = r.note, true
	}
	if !changed {
		return 0, 0, 1, nil
	}
	encoded, err := json.Marshal(groups)
	if err != nil {
		return 0, 0, 0, err
	}
	_, err = db.Exec(`UPDATE contacts SET company=?,title=?,phone=?,note=?,groups_json=?,updated_at=? WHERE id=?`, nextComp, nextTitle, nextPhone, nextNote, string(encoded), nowMs, existID)
	if err != nil {
		return 0, 0, 0, err
	}
	return 0, 1, 0, nil
}
