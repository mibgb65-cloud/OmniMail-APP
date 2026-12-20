package contacts

import (
	"database/sql"

	"omnimail/internal/apperr"
	"omnimail/internal/groupname"
)

type groupQueryer interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

func validGroupName(name string) bool {
	return groupname.Valid(name)
}

func loadGroupNames(q groupQueryer) ([]string, error) {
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
	return names, rows.Err()
}

// findGroup 按 Go Unicode 大小写折叠查找已有分组，返回数据库中的规范名称。
func findGroup(q groupQueryer, name string) (string, bool, error) {
	names, err := loadGroupNames(q)
	if err != nil {
		return "", false, err
	}
	if i := groupname.Index(names, name); i >= 0 {
		return groupname.Canonical(names[i]), true, nil
	}
	return "", false, nil
}

func requireGroup(tx *sql.Tx, name string) (string, error) {
	existing, ok, err := findGroup(tx, name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", apperr.New(apperr.CodeInvalidInput, "分组已变更，请重新选择")
	}
	return existing, nil
}

type groupIndex struct {
	q     groupQueryer
	names []string
}

func newGroupIndex(q groupQueryer) (*groupIndex, error) {
	names, err := loadGroupNames(q)
	if err != nil {
		return nil, err
	}
	return &groupIndex{q: q, names: names}, nil
}

func (idx *groupIndex) find(name string) (string, bool) {
	if i := groupname.Index(idx.names, name); i >= 0 {
		return groupname.Canonical(idx.names[i]), true
	}
	return "", false
}

func (idx *groupIndex) ensure(name string) (string, error) {
	name = groupname.Canonical(name)
	if !groupname.ValidStored(name) {
		return "", apperr.New(apperr.CodeInvalidInput, "分组名称需为 1 至 80 个字符")
	}
	if existing, ok := idx.find(name); ok {
		return existing, nil
	}
	if !groupname.Valid(name) {
		return "", apperr.New(apperr.CodeInvalidInput, "分组名称需为 1 至 80 个字符")
	}
	if _, err := idx.q.Exec(`INSERT OR IGNORE INTO contact_groups(name) VALUES (?)`, name); err != nil {
		return "", err
	}
	idx.names = append(idx.names, name)
	return name, nil
}

func (idx *groupIndex) canonicalList(names []string) ([]string, error) {
	out := []string{}
	for _, raw := range names {
		if !groupname.ValidStored(raw) {
			continue
		}
		canonical, err := idx.ensure(raw)
		if err != nil {
			return nil, err
		}
		if groupname.Index(out, canonical) < 0 {
			out = append(out, canonical)
		}
	}
	return out, nil
}

func ensureGroup(q groupQueryer, name string) (string, error) {
	idx, err := newGroupIndex(q)
	if err != nil {
		return "", err
	}
	return idx.ensure(name)
}

func canonicalGroupList(q groupQueryer, names []string) ([]string, error) {
	idx, err := newGroupIndex(q)
	if err != nil {
		return nil, err
	}
	return idx.canonicalList(names)
}
