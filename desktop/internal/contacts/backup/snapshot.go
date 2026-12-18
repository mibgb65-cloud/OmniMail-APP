package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

const MaxBytes = 8 << 20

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

func validAddress(s string) bool {
	if len(s) > 254 || s != strings.ToLower(s) || strings.ContainsAny(s, "<>;，；,\"\\\r\n\t ") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Name == "" && addr.Address == s
}

func (s snapshot) check() error {
	if s.Version != 1 || len(s.People)+len(s.Groups) == 0 {
		return invalid
	}
	if len(s.Groups) > 10000 || len(s.People) > 50000 {
		return tooLarge
	}
	groups := make(map[string]bool)
	for _, name := range s.Groups {
		if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 80 || strings.IndexFunc(name, unicode.IsControl) >= 0 || groups[name] {
			return invalid
		}
		groups[name] = true
	}
	seen := make(map[string]bool)
	for _, p := range s.People {
		if len(p.Note) > 1<<20 || len(p.Groups) > len(groups) || len(p.Aliases) > 10000 {
			return invalid
		}
		for _, v := range []string{p.Name, p.Company, p.Title, p.Phone} {
			if len(v) > 8192 || strings.ContainsRune(v, 0) {
				return invalid
			}
		}
		for _, addr := range append([]string{p.Email}, p.Aliases...) {
			if !validAddress(addr) || seen[addr] {
				return invalid
			}
			seen[addr] = true
		}
		for _, g := range p.Groups {
			if !groups[g] {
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
	known := map[string]bool{}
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
		known[name] = true
		s.Groups = append(s.Groups, name)
	}
	if err = groups.Err(); err != nil {
		return s, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT name,lower(email),company,title,phone,note,is_vip,is_blocked,groups_json,user_edited=0,
 (SELECT json_group_array(lower(a.email)) FROM contact_aliases a WHERE a.contact_id=c.id)
 FROM contacts c ORDER BY c.id LIMIT 50001`)
	if err != nil {
		return s, err
	}
	defer rows.Close()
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
		if json.Unmarshal([]byte(names), &p.Groups) != nil || json.Unmarshal([]byte(aliases), &p.Aliases) != nil {
			return s, invalid
		}
		for _, name := range p.Groups {
			if !known[name] {
				known[name] = true
				s.Groups = append(s.Groups, name)
			}
		}
		s.People = append(s.People, p)
	}
	if err = rows.Err(); err != nil {
		return s, err
	}
	return s, nil
}
