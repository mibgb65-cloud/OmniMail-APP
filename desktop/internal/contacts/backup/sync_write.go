package backup

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"time"

	"omnimail/internal/groupname"
)

// 同步只修改发生变化的行，保留已有联系人的来源、往来次数和本机标识。
func writeChanges(tx *sql.Tx, delta change) error {
	for _, name := range delta.DropGroups {
		matches, err := matchingGroups(tx, name)
		if err != nil {
			return err
		}
		for _, match := range matches {
			if _, err := tx.Exec("DELETE FROM contact_groups WHERE name=?", match); err != nil {
				return err
			}
		}
	}
	for _, name := range delta.Groups {
		if _, err := tx.Exec("INSERT OR IGNORE INTO contact_groups(name) VALUES(?)", name); err != nil {
			return err
		}
	}
	ids, err := loadContactIDs(tx)
	if err != nil {
		return err
	}
	for _, addr := range delta.Delete {
		key := addressKey(addr)
		id, ok := ids[key]
		if !ok {
			continue
		}
		if _, err := tx.Exec("DELETE FROM contact_aliases WHERE contact_id=?", id); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM contacts WHERE id=?", id); err != nil {
			return err
		}
		delete(ids, key)
	}
	editIDs := make([]string, len(delta.Edits))
	exists := make([]bool, len(delta.Edits))
	for i, edit := range delta.Edits {
		key := addressKey(edit.After.Email)
		if id, ok := ids[key]; ok {
			editIDs[i] = id
			exists[i] = true
			if _, err := tx.Exec("DELETE FROM contact_aliases WHERE contact_id=?", id); err != nil {
				return err
			}
		} else {
			editIDs[i] = "cnt-" + rand.Text()
		}
	}
	now := time.Now().UnixMilli()
	for i, edit := range delta.Edits {
		p := edit.After
		groups, err := json.Marshal(p.Groups)
		if err != nil {
			return err
		}
		id := editIDs[i]
		if exists[i] {
			_, err = tx.Exec(`UPDATE contacts SET name=?,company=?,title=?,phone=?,note=?,groups_json=?,is_vip=?,is_blocked=?,user_edited=1,updated_at=? WHERE id=?`,
				p.Name, p.Company, p.Title, p.Phone, p.Note, string(groups), p.VIP, p.Blocked, now, id)
		} else {
			_, err = tx.Exec(`INSERT INTO contacts(id,name,email,company,title,phone,note,groups_json,is_vip,is_blocked,user_edited,updated_at)
     VALUES(?,?,?,?,?,?,?,?,?,?,1,?)`, id, p.Name, p.Email, p.Company, p.Title, p.Phone, p.Note, string(groups), p.VIP, p.Blocked, now)
			if err == nil {
				ids[addressKey(p.Email)] = id
			}
		}
		if err != nil {
			return err
		}
		for _, a := range p.Aliases {
			if _, err = tx.Exec("INSERT INTO contact_aliases(email,contact_id) VALUES(?,?)", addressKey(a), id); err != nil {
				return err
			}
		}
	}
	return nil
}

func matchingGroups(tx *sql.Tx, name string) ([]string, error) {
	rows, err := tx.Query("SELECT name FROM contact_groups")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var candidate string
		if err := rows.Scan(&candidate); err != nil {
			return nil, err
		}
		if groupname.Same(candidate, name) {
			out = append(out, candidate)
		}
	}
	return out, rows.Err()
}
