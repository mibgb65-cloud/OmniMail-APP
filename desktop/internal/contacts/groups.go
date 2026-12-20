package contacts

import (
	"database/sql"

	"omnimail/internal/apperr"
	"omnimail/internal/groupname"
)

func ListGroupNames(db *sql.DB) ([]string, error) {
	names, err := loadGroupNames(db)
	if err != nil {
		return nil, err
	}
	return groupname.Dedupe(names), nil
}

// 目录和成员在同一个事务里更新，避免批量移动只完成一部分。
func EditGroup(db *sql.DB, action, source, target string, ids []string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := normalizeContactGroupsTx(tx); err != nil {
		return err
	}
	invalid := apperr.New(apperr.CodeInvalidInput, "请选择有效的分组和联系人")
	switch action {
	case "create", "rename", "delete":
		if len(ids) != 0 || (action == "create" && source != "") || (action == "delete" && target != "") {
			return invalid
		}
		if action != "create" {
			canonical, err := requireGroup(tx, source)
			if err != nil {
				return err
			}
			source = canonical
		}
		if action != "delete" {
			target = groupname.Canonical(target)
			if !validGroupName(target) {
				return apperr.New(apperr.CodeInvalidInput, "分组名称需为 1 至 80 个字符")
			}
			if source == target {
				return apperr.New(apperr.CodeInvalidInput, "该分组名称已存在")
			}
			if existing, ok, err := findGroup(tx, target); err != nil {
				return err
			} else if ok && !groupname.Same(existing, source) {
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
		if len(ids) == 0 || (source != "") != (action != "add") || (target != "") != (action != "remove") {
			return invalid
		}
		if source != "" {
			canonical, err := requireGroup(tx, source)
			if err != nil {
				return err
			}
			source = canonical
		}
		if target != "" {
			canonical, err := requireGroup(tx, target)
			if err != nil {
				return err
			}
			target = canonical
		}
		if source == target || groupname.Same(source, target) {
			return invalid
		}
	default:
		return invalid
	}
	if err := updateMembers(tx, ids, source, target); err != nil {
		return err
	}
	return tx.Commit()
}
