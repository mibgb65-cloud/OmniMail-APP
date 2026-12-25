package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/contactval"
	"omnimail/internal/groupname"
)

const MaxBytes = contactval.MaxStoredBytes

var invalid = apperr.New(apperr.CodeInvalidInput, "通讯录备份格式有误或已损坏")
var tooLarge = apperr.New(apperr.CodeInvalidInput, "通讯录备份超过 8 MB 或人数过多")

type person struct {
	Name     string
	Email    string
	Company  string
	Title    string
	Phone    string
	Note     string
	VIP      bool
	Blocked  bool
	Groups   []string
	Aliases  []string
	Inferred bool `json:"-"`
}

type snapshot struct {
	Version int
	Groups  []string
	People  []person
}

type Summary struct {
	Contacts int `json:"contacts"`
	Groups   int `json:"groups"`
	Added    int `json:"added"`
}

// validAddress 兼容旧版本已写入的异常地址，避免整本通讯录无法备份或同步。
func validAddress(s string) bool {
	return contactval.ValidStoredAddress(s)
}

func (s snapshot) check() error {
	if s.Version != 1 || len(s.People)+len(s.Groups) == 0 {
		return invalid
	}
	if len(s.Groups) > 10000 || len(s.People) > 50000 {
		return tooLarge
	}
	groups := make([]string, 0, len(s.Groups))
	seenGroup := make(map[string]bool, len(s.Groups))
	for _, name := range s.Groups {
		if !groupname.ValidStored(name) || seenGroup[name] {
			return invalid
		}
		seenGroup[name] = true
		groups = append(groups, name)
	}
	seen := make(map[string]bool)
	for _, p := range s.People {
		if !contactval.ValidStoredText(p.Note) || len(p.Groups) > 10000 || len(p.Aliases) > 10000 {
			return invalid
		}
		for _, v := range []string{p.Name, p.Company, p.Title, p.Phone} {
			if !contactval.ValidStoredText(v) {
				return invalid
			}
		}
		for _, addr := range append([]string{p.Email}, p.Aliases...) {
			key := addressKey(addr)
			if !validAddress(addr) || seen[key] {
				return invalid
			}
			seen[key] = true
		}
		for _, g := range p.Groups {
			if groupname.Index(groups, g) < 0 {
				return invalid
			}
		}
	}
	return nil
}

// 同一次读取包含空组及只有旧联系人记录中才有的组名。邮箱身份、往来记录和企业目录不进入备份。
func readSnapshot(ctx context.Context, db *sql.DB) (snapshot, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return snapshot{}, err
	}
	defer tx.Rollback()
	s, err := snapshotInTx(ctx, tx)
	if err != nil {
		return s, err
	}
	return s, s.check()
}

func snapshotInTx(ctx context.Context, tx *sql.Tx) (snapshot, error) {
	s := snapshot{Version: 1}
	existing := []string{}
	groups, err := tx.QueryContext(ctx, "SELECT name FROM contact_groups ORDER BY rowid")
	if err != nil {
		return s, err
	}
	defer groups.Close()
	for groups.Next() {
		var name string
		if err = groups.Scan(&name); err != nil {
			return s, err
		}
		existing = append(existing, name)
	}
	if err = groups.Err(); err != nil {
		return s, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT name,email,company,title,phone,note,is_vip,is_blocked,groups_json,user_edited=0,
 (SELECT json_group_array(a.email) FROM contact_aliases a WHERE a.contact_id=c.id)
 FROM contacts c ORDER BY c.id LIMIT 50001`)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	all := append([]string{}, existing...)
	people := []person{}
	total := 0
	for rows.Next() {
		var p person
		var names, aliases string
		if err = rows.Scan(&p.Name, &p.Email, &p.Company, &p.Title, &p.Phone, &p.Note, &p.VIP, &p.Blocked, &names, &p.Inferred, &aliases); err != nil {
			return s, err
		}
		total += len(p.Name) + len(p.Email) + len(p.Company) + len(p.Title) + len(p.Phone) + len(p.Note) + len(names) + len(aliases)
		if total > MaxBytes {
			return s, tooLarge
		}
		if json.Unmarshal([]byte(names), &p.Groups) != nil {
			p.Groups = nil
		}
		if json.Unmarshal([]byte(aliases), &p.Aliases) != nil {
			return s, invalid
		}
		p.Email = strings.ToLower(p.Email)
		for i := range p.Aliases {
			p.Aliases[i] = strings.ToLower(p.Aliases[i])
		}
		all = append(all, p.Groups...)
		people = append(people, p)
	}
	if err = rows.Err(); err != nil {
		return s, err
	}
	canonical := groupname.Dedupe(all)
	s.Groups = canonical
	for _, p := range people {
		next := []string{}
		for _, raw := range p.Groups {
			name, ok := groupname.Resolve(canonical, raw)
			if !ok || groupname.Index(next, name) >= 0 {
				continue
			}
			next = append(next, name)
		}
		p.Groups = next
		s.People = append(s.People, p)
	}
	return s, nil
}

func decodeStoredGroups(raw string) []string {
	var groups []string
	if err := json.Unmarshal([]byte(raw), &groups); err != nil {
		return nil
	}
	return groups
}
