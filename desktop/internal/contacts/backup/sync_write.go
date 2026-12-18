package backup

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"time"
)

// 同步只修改发生变化的行，保留已有联系人的来源、往来次数和本机标识。
func writeChanges(tx *sql.Tx, delta change) error {
	for _, name := range delta.DropGroups {
		if _, err := tx.Exec("DELETE FROM contact_groups WHERE name=?", name); err != nil {
			return err
		}
	}
	for _, name := range delta.Groups {
		if _, err := tx.Exec("INSERT OR IGNORE INTO contact_groups(name) VALUES(?)", name); err != nil {
			return err
		}
	}
	for _, addr := range delta.Delete {
		if _, err := tx.Exec("DELETE FROM contacts WHERE email=? COLLATE NOCASE", addr); err != nil {
			return err
		}
	}
	for _, edit := range delta.Edits {
		if _, err := tx.Exec(`DELETE FROM contact_aliases WHERE contact_id IN (SELECT id FROM contacts WHERE email=? COLLATE NOCASE)`, edit.After.Email); err != nil {
			return err
		}
	}
	now := time.Now().UnixMilli()
	for _, edit := range delta.Edits {
		p := edit.After
		groups, err := json.Marshal(p.Groups)
		if err != nil {
			return err
		}
		var id string
		err = tx.QueryRow("SELECT id FROM contacts WHERE email=? COLLATE NOCASE", p.Email).Scan(&id)
		if err == sql.ErrNoRows {
			id = "cnt-" + rand.Text()
			_, err = tx.Exec(`INSERT INTO contacts(id,name,email,company,title,phone,note,groups_json,is_vip,is_blocked,user_edited,updated_at)
     VALUES(?,?,?,?,?,?,?,?,?,?,1,?)`, id, p.Name, p.Email, p.Company, p.Title, p.Phone, p.Note, string(groups), p.VIP, p.Blocked, now)
		} else if err == nil {
			_, err = tx.Exec(`UPDATE contacts SET name=?,company=?,title=?,phone=?,note=?,groups_json=?,is_vip=?,is_blocked=?,user_edited=1,updated_at=? WHERE id=?`,
				p.Name, p.Company, p.Title, p.Phone, p.Note, string(groups), p.VIP, p.Blocked, now, id)
		}
		if err != nil {
			return err
		}
		for _, a := range p.Aliases {
			if _, err = tx.Exec("INSERT INTO contact_aliases(email,contact_id) VALUES(?,?)", a, id); err != nil {
				return err
			}
		}
	}
	return nil
}
