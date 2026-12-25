package backup

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"slices"
	"time"

	"omnimail/internal/groupname"
)

func loadLocalGroups(ctx context.Context, tx *sql.Tx) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT name FROM contact_groups ORDER BY rowid")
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
	return names, rows.Err()
}

func merge(ctx context.Context, db *sql.DB, s snapshot) (Summary, error) {
	var zero Summary
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	local, err := loadLocalGroups(ctx, tx)
	if err != nil {
		return zero, err
	}
	canonical := groupname.Dedupe(append(append([]string{}, local...), s.Groups...))
	if !slices.Equal(local, canonical) {
		if _, err := tx.ExecContext(ctx, `DELETE FROM contact_groups`); err != nil {
			return zero, err
		}
		for _, name := range canonical {
			if _, err := tx.ExecContext(ctx, `INSERT INTO contact_groups(name) VALUES(?)`, name); err != nil {
				return zero, err
			}
		}
	}
	groups := make(map[string]string, len(s.Groups))
	for _, name := range s.Groups {
		resolved, ok := groupname.Resolve(canonical, name)
		if !ok {
			resolved = groupname.Canonical(name)
		}
		groups[name] = resolved
	}
	addresses, err := loadLocalAddresses(ctx, tx)
	if err != nil {
		return zero, err
	}
	result := Summary{Contacts: len(s.People), Groups: len(s.Groups)}
	now := time.Now().UnixMilli()
	for _, p := range s.People {
		if err = ctx.Err(); err != nil {
			return zero, err
		}
		added, err := mergePerson(tx, p, groups, canonical, addresses, now)
		if err != nil {
			return zero, err
		}
		if added {
			result.Added++
		}
	}
	if err = tx.Commit(); err != nil {
		return zero, err
	}
	return result, nil
}

func mergePerson(tx *sql.Tx, p person, groups map[string]string, canonical []string, addresses *localAddresses, now int64) (bool, error) {
	var id string
	var missing []string
	for _, address := range append([]string{p.Email}, p.Aliases...) {
		if owner, ok := addresses.find(address); ok {
			// 多个邮箱已分属不同的本机联系人时，不改变现有归属。
			if id == "" {
				id = owner
			}
			continue
		}
		missing = append(missing, address)
	}
	added := id == ""
	names := []string{}
	keepRaw := ""
	if added {
		var key [16]byte
		if _, err := rand.Read(key[:]); err != nil {
			return false, err
		}
		id = "cnt-" + hex.EncodeToString(key[:])
		missing = missing[1:]
	} else {
		var raw string
		if err := tx.QueryRow("SELECT groups_json FROM contacts WHERE id=?", id).Scan(&raw); err != nil {
			return false, err
		}
		existing := decodeStoredGroups(raw)
		if existing == nil && raw != "" && raw != "[]" && raw != "null" {
			keepRaw = raw
		}
		for _, name := range existing {
			if resolved, ok := groupname.Resolve(canonical, name); ok && groupname.Index(names, resolved) < 0 {
				names = append(names, resolved)
			}
		}
	}
	for _, group := range p.Groups {
		name := groups[group]
		if name == "" {
			if resolved, ok := groupname.Resolve(canonical, group); ok {
				name = resolved
			} else {
				name = groupname.Canonical(group)
			}
		}
		if groupname.Index(names, name) < 0 {
			names = append(names, name)
		}
	}
	raw, err := json.Marshal(names)
	if err != nil {
		return false, err
	}
	encoded := string(raw)
	if keepRaw != "" && len(p.Groups) == 0 {
		encoded = keepRaw
	}
	if added {
		_, err = tx.Exec(`INSERT INTO contacts(id,name,email,company,title,phone,note,is_vip,is_blocked,groups_json,user_edited,updated_at)
    VALUES (?,?,?,?,?,?,?,?,? OR EXISTS(SELECT 1 FROM blacklist_entries WHERE kind='address' AND target=?),?,1,?)`,
			id, p.Name, p.Email, p.Company, p.Title, p.Phone, p.Note, p.VIP, p.Blocked, p.Email, encoded, now)
	} else {
		_, err = tx.Exec(`UPDATE contacts SET groups_json=?,
  name=CASE WHEN name='' OR user_edited=0 AND ?<>'' THEN ? ELSE name END,
  company=coalesce(nullif(company,''),?),title=coalesce(nullif(title,''),?),
  phone=coalesce(nullif(phone,''),?),note=coalesce(nullif(note,''),?),
  is_vip=MAX(is_vip,?),is_blocked=MAX(is_blocked,?),user_edited=1,updated_at=? WHERE id=?`,
			encoded, p.Name, p.Name, p.Company, p.Title, p.Phone, p.Note, p.VIP, p.Blocked, now, id)
	}
	if err != nil {
		return false, err
	}
	if added {
		addresses.addContact(p.Email, id)
	}
	for _, alias := range missing {
		if _, err = tx.Exec("INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)", addressKey(alias), id); err != nil {
			return false, err
		}
		addresses.addAlias(alias, id)
	}
	return added, nil
}
