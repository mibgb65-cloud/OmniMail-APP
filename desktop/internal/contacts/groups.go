package contacts

import (
	"database/sql"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

func ListGroupNames(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT name FROM contact_groups ORDER BY rowid`)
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

func validGroupName(name string) bool {
	return name != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= 80 && strings.IndexFunc(name, unicode.IsControl) < 0
}

func requireGroup(tx *sql.Tx, name string) error {
	var exists bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM contact_groups WHERE name=?)`, name).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return apperr.New(apperr.CodeInvalidInput, "分组已变更，请重新选择")
	}
	return nil
}

// 目录和成员在同一个事务里更新，避免批量移动只完成一部分。
func EditGroup(db *sql.DB, action, source, target string, ids []string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	invalid := apperr.New(apperr.CodeInvalidInput, "请选择有效的分组和联系人")
	switch action {
	case "create", "rename", "delete":
		if len(ids) != 0 || (action == "create" && source != "") || (action == "delete" && target != "") {
			return invalid
		}
		if action != "create" {
			if err := requireGroup(tx, source); err != nil {
				return err
			}
		}
		if action != "delete" {
			target = strings.TrimSpace(target)
			if !validGroupName(target) {
				return apperr.New(apperr.CodeInvalidInput, "分组名称需为 1 至 80 个字符")
			}
			var duplicate bool
			if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM contact_groups WHERE name=? COLLATE NOCASE AND name<>?)`, target, source).Scan(&duplicate); err != nil {
				return err
			}
			if duplicate || source == target {
				return apperr.New(apperr.CodeInvalidInput, "该分组名称已存在")
			}
		}
		switch action {
		case "create":
			_, err = tx.Exec(`INSERT INTO contact_groups(name) VALUES (?)`, target)
		case "rename":
			_, err = tx.Exec(`UPDATE contact_groups SET name=? WHERE name=?`, target, source)
		case "delete":
			_, err = tx.Exec(`DELETE FROM contact_groups WHERE name=?`, source)
		}
		if err != nil {
			return err
		}
		if action != "create" {
			ids, err = groupMemberIDs(tx, source)
			if err != nil {
				return err
			}
		}
	case "add", "move", "remove":
		if len(ids) == 0 || (source != "") != (action != "add") || (target != "") != (action != "remove") || source == target {
			return invalid
		}
		for _, name := range []string{source, target} {
			if name != "" {
				if err := requireGroup(tx, name); err != nil {
					return err
				}
			}
		}
	default:
		return invalid
	}
	if err := updateMembers(tx, ids, source, target); err != nil {
		return err
	}
	return tx.Commit()
}
