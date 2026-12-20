package contacts

import (
	"database/sql"
	"encoding/json"
	"slices"

	"omnimail/internal/groupname"
)

type contactGroupRecord struct {
	id     string
	raw    string
	groups []string
	valid  bool
}

// normalizeContactGroupsTx 合并存量大小写别名并去重成员，保证后续重命名/删除不会留下幽灵组。
func normalizeContactGroupsTx(tx *sql.Tx) error {
	existing, err := loadGroupNames(tx)
	if err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT id, groups_json FROM contacts ORDER BY rowid`)
	if err != nil {
		return err
	}
	records := []contactGroupRecord{}
	all := append([]string{}, existing...)
	for rows.Next() {
		var rec contactGroupRecord
		if err := rows.Scan(&rec.id, &rec.raw); err != nil {
			rows.Close()
			return err
		}
		if err := json.Unmarshal([]byte(rec.raw), &rec.groups); err == nil {
			rec.valid = true
			all = append(all, rec.groups...)
		}
		records = append(records, rec)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	canonical := groupname.Dedupe(all)
	if !slices.Equal(existing, canonical) {
		if _, err := tx.Exec(`DELETE FROM contact_groups`); err != nil {
			return err
		}
		for _, name := range canonical {
			if _, err := tx.Exec(`INSERT INTO contact_groups(name) VALUES (?)`, name); err != nil {
				return err
			}
		}
	}
	for _, rec := range records {
		if !rec.valid {
			continue
		}
		next := []string{}
		for _, raw := range rec.groups {
			name, ok := groupname.Resolve(canonical, raw)
			if !ok || groupname.Index(next, name) >= 0 {
				continue
			}
			next = append(next, name)
		}
		encoded, err := json.Marshal(next)
		if err != nil {
			return err
		}
		if string(encoded) == rec.raw {
			continue
		}
		if _, err := tx.Exec(`UPDATE contacts SET groups_json=? WHERE id=?`, string(encoded), rec.id); err != nil {
			return err
		}
	}
	return nil
}

func canonicalizeContactGroups(item *ContactItemDTO, canonical []string) {
	next := []string{}
	for _, raw := range item.Groups {
		name, ok := groupname.Resolve(canonical, raw)
		if !ok || groupname.Index(next, name) >= 0 {
			continue
		}
		next = append(next, name)
	}
	item.Groups = next
}

type groupNameReader interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func loadCanonicalGroupNames(q groupNameReader) ([]string, error) {
	rows, err := q.Query(`SELECT name FROM contact_groups ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return groupname.Dedupe(names), nil
}
