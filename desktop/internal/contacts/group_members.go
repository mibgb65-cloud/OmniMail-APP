package contacts

import (
	"database/sql"
	"encoding/json"
	"slices"
	"time"

	"omnimail/internal/apperr"
)

func groupMemberIDs(tx *sql.Tx, name string) ([]string, error) {
	rows, err := tx.Query(`SELECT id FROM contacts WHERE EXISTS(SELECT 1 FROM json_each(groups_json) WHERE value=?)`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func updateMembers(tx *sql.Tx, ids []string, source, target string) error {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(ids))
	now := time.Now().UnixMilli()
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		var raw string
		err := tx.QueryRow(`SELECT groups_json FROM contacts WHERE id=?`, id).Scan(&raw)
		if err == sql.ErrNoRows {
			return apperr.New(apperr.CodeInvalidInput, "联系人已变更，请刷新后重试")
		}
		if err != nil {
			return err
		}
		var groups []string
		if err := json.Unmarshal([]byte(raw), &groups); err != nil {
			return err
		}
		if source != "" {
			if !slices.Contains(groups, source) {
				return apperr.New(apperr.CodeInvalidInput, "成员已移出该分组，请刷新后重试")
			}
			groups = slices.DeleteFunc(groups, func(group string) bool { return group == source })
		}
		if target != "" && !slices.Contains(groups, target) {
			groups = append(groups, target)
		}
		encoded, err := json.Marshal(groups)
		if err != nil {
			return err
		}
		if string(encoded) == raw {
			continue
		}
		if _, err = tx.Exec(`UPDATE contacts SET groups_json=?,updated_at=? WHERE id=?`, string(encoded), now, id); err != nil {
			return err
		}
	}
	return nil
}

func Directory(db *sql.DB) ([]ContactItemDTO, error) {
	return listContacts(db, ContactQuery{}, -1)
}
