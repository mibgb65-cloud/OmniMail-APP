package backup

import (
	"maps"
	"slices"

	"omnimail/internal/groupname"
)

// 按主邮箱与分组名跨设备匹配。本地数据库的行标识、邮件计数与来源账号不参与同步。
type book struct {
	People        map[string]person
	Groups        map[string]bool
	Removed       map[string]bool
	RemovedGroups map[string]bool
}

func emptyBook() book {
	return book{map[string]person{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
}

func (b book) clone() book {
	return book{maps.Clone(b.People), maps.Clone(b.Groups), maps.Clone(b.Removed), maps.Clone(b.RemovedGroups)}
}

func index(s snapshot) book {
	b := emptyBook()
	for _, g := range groupname.Dedupe(s.Groups) {
		b.Groups[g] = true
	}
	for _, p := range s.People {
		groups := []string{}
		for _, name := range p.Groups {
			g := matchingName(b.Groups, name)
			if g == "" {
				g = groupname.Canonical(name)
			}
			if groupname.Index(groups, g) < 0 {
				groups = append(groups, g)
			}
		}
		p.Groups = sorted(groups)
		p.Aliases = sorted(p.Aliases)
		b.People[p.Email] = p
	}
	return b
}

func sorted(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}

func same(a, b person) bool {
	return a.Name == b.Name && a.Email == b.Email && a.Company == b.Company && a.Title == b.Title && a.Phone == b.Phone && a.Note == b.Note && a.VIP == b.VIP && a.Blocked == b.Blocked && slices.Equal(a.Groups, b.Groups) && slices.Equal(a.Aliases, b.Aliases)
}

type change struct {
	ID         string
	Parent     string   `json:",omitempty"`
	Groups     []string `json:",omitempty"`
	DropGroups []string `json:",omitempty"`
	Delete     []string `json:",omitempty"`
	Edits      []edit   `json:",omitempty"`
}
type edit struct {
	Before *person `json:",omitempty"`
	After  person
}

func difference(base, next book) change {
	var out change
	for name := range base.Groups {
		if !next.Groups[name] {
			out.DropGroups = append(out.DropGroups, name)
		}
	}
	for name := range next.Groups {
		if !base.Groups[name] {
			out.Groups = append(out.Groups, name)
		}
	}
	for email := range base.People {
		if _, exists := next.People[email]; !exists {
			out.Delete = append(out.Delete, email)
		}
	}
	for email, current := range next.People {
		prior, exists := base.People[email]
		if exists && same(prior, current) {
			continue
		}
		e := edit{After: current}
		if exists {
			e.Before = &prior
		}
		out.Edits = append(out.Edits, e)
	}
	return out
}

func (c change) empty() bool { return len(c.Groups)+len(c.DropGroups)+len(c.Delete)+len(c.Edits) == 0 }

func (b book) check() error {
	if len(b.People)+len(b.Groups) == 0 {
		return nil
	}
	s := snapshot{Version: 1}
	for g := range b.Groups {
		s.Groups = append(s.Groups, g)
	}
	for _, p := range b.People {
		s.People = append(s.People, p)
	}
	return s.check()
}
