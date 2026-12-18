package backup

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

func merge(ctx context.Context, db *sql.DB, s snapshot) (Summary, error) {
	var zero Summary
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	groups := make(map[string]string)
	for _, name := range s.Groups {
		var local string
		err = tx.QueryRowContext(ctx, "SELECT name FROM contact_groups WHERE name=? COLLATE NOCASE LIMIT 1", name).Scan(&local)
		if err == sql.ErrNoRows {
			local = name
			_, err = tx.ExecContext(ctx, "INSERT INTO contact_groups(name) VALUES(?)", name)
		}
		if err != nil {
			return zero, err
		}
		groups[name] = local
	}
	result := Summary{Contacts: len(s.People), Groups: len(s.Groups)}
	now := time.Now().UnixMilli()
	for _, p := range s.People {
		if err = ctx.Err(); err != nil {
			return zero, err
		}
		added, err := mergePerson(tx, p, groups, now)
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

func mergePerson(tx *sql.Tx, p person, groups map[string]string, now int64) (bool, error) {
	var id string
	var missing []string
	for _, address := range append([]string{p.Email}, p.Aliases...) {
		var owner string
		err := tx.QueryRow(`SELECT id FROM contacts WHERE email=? COLLATE NOCASE
   UNION ALL SELECT contact_id FROM contact_aliases WHERE email=? LIMIT 1`, address, address).Scan(&owner)
		if err == sql.ErrNoRows {
			missing = append(missing, address)
			continue
		}
		if err != nil {
			return false, err
		}
		// 多个邮箱已分属不同的本机联系人时，不改变现有归属。
		if id == "" {
			id = owner
		}
	}
	added := id == ""
	names := []string{}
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
		if err := json.Unmarshal([]byte(raw), &names); err != nil {
			return false, err
		}
	}
	seen := map[string]bool{}
	for _, name := range names {
		seen[strings.ToLower(name)] = true
	}
	for _, group := range p.Groups {
		name := groups[group]
		if !seen[strings.ToLower(name)] {
			names = append(names, name)
			seen[strings.ToLower(name)] = true
		}
	}
	raw, err := json.Marshal(names)
	if err != nil {
		return false, err
	}
	if added {
		_, err = tx.Exec(`INSERT INTO contacts(id,name,email,company,title,phone,note,is_vip,is_blocked,groups_json,user_edited,updated_at)
    VALUES (?,?,?,?,?,?,?,?,? OR EXISTS(SELECT 1 FROM blacklist_entries WHERE kind='address' AND target=?),?,1,?)`,
			id, p.Name, p.Email, p.Company, p.Title, p.Phone, p.Note, p.VIP, p.Blocked, p.Email, string(raw), now)
	} else {
		_, err = tx.Exec(`UPDATE contacts SET groups_json=?,
  name=CASE WHEN name='' OR user_edited=0 AND ?<>'' THEN ? ELSE name END,
  company=coalesce(nullif(company,''),?),title=coalesce(nullif(title,''),?),
  phone=coalesce(nullif(phone,''),?),note=coalesce(nullif(note,''),?),
  is_vip=MAX(is_vip,?),is_blocked=MAX(is_blocked,?),user_edited=1,updated_at=? WHERE id=?`,
			string(raw), p.Name, p.Name, p.Company, p.Title, p.Phone, p.Note, p.VIP, p.Blocked, now, id)
	}
	if err != nil {
		return false, err
	}
	for _, alias := range missing {
		if _, err = tx.Exec("INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)", alias, id); err != nil {
			return false, err
		}
	}
	return added, nil
}
