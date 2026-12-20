package backup

import (
	"slices"

	"omnimail/internal/groupname"
)

// 只替换实际修改的字段。同一字段冲突按 IMAP UID 顺序决定，成员和别名分别按集合增删。
func updated[T comparable](old, next, current T) T {
	if old != next {
		return next
	}
	return current
}
func reconcileSet(old, next, current []string) []string {
	values := make(map[string]bool)
	for _, v := range current {
		values[v] = true
	}
	for _, v := range old {
		if !slices.Contains(next, v) {
			delete(values, v)
		}
	}
	for _, v := range next {
		if !slices.Contains(old, v) {
			values[v] = true
		}
	}
	result := make([]string, 0, len(values))
	for v := range values {
		result = append(result, v)
	}
	slices.Sort(result)
	return result
}

func editPerson(e edit, p person) person {
	n := e.After
	if p.Email == "" {
		return n
	}
	if e.Before == nil {
		// 新设备加入时已有的地址以云端资料为主，填补空项并合并成员。
		p.Name = firstText(p.Name, n.Name)
		p.Company = firstText(p.Company, n.Company)
		p.Title = firstText(p.Title, n.Title)
		p.Phone = firstText(p.Phone, n.Phone)
		p.Note = firstText(p.Note, n.Note)
		p.VIP = p.VIP || n.VIP
		p.Blocked = p.Blocked || n.Blocked
		p.Groups = reconcileGroups(nil, n.Groups, p.Groups)
		p.Aliases = reconcileSet(nil, n.Aliases, p.Aliases)
		return p
	}
	o := e.Before
	p.Name = updated(o.Name, n.Name, p.Name)
	p.Company = updated(o.Company, n.Company, p.Company)
	p.Title = updated(o.Title, n.Title, p.Title)
	p.Phone = updated(o.Phone, n.Phone, p.Phone)
	p.Note = updated(o.Note, n.Note, p.Note)
	p.VIP = updated(o.VIP, n.VIP, p.VIP)
	p.Blocked = updated(o.Blocked, n.Blocked, p.Blocked)
	p.Groups = reconcileGroups(o.Groups, n.Groups, p.Groups)
	p.Aliases = reconcileSet(o.Aliases, n.Aliases, p.Aliases)
	return p
}
func firstText(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (b book) apply(c change, joining bool) error {
	for _, email := range c.Delete {
		if !validAddress(email) {
			return invalid
		}
		b.Removed[email] = true
		delete(b.People, email)
	}
	for _, g := range c.DropGroups {
		if !checkedName(g) {
			return invalid
		}
		g = groupname.Canonical(g)
		if existing := matchingName(b.Groups, g); existing != "" {
			g = existing
		}
		b.RemovedGroups[g] = true
		delete(b.Groups, g)
	}
	for _, g := range c.Groups {
		if !checkedName(g) {
			return invalid
		}
		g = groupname.Canonical(g)
		if joining && groupRemoved(b.RemovedGroups, g) {
			continue
		}
		if matchingName(b.Groups, g) == "" {
			b.Groups[g] = true
		}
		deleteGroup(b.RemovedGroups, g)
	}
	owners := map[string]string{}
	for _, p := range b.People {
		owners[p.Email] = p.Email
		for _, a := range p.Aliases {
			owners[a] = p.Email
		}
	}
	for _, e := range c.Edits {
		email := e.After.Email
		if !validAddress(email) || e.Before != nil && e.Before.Email != email {
			return invalid
		}
		if b.Removed[email] && (joining || e.Before != nil || e.After.Inferred) && owners[email] == "" {
			continue
		}
		// 同一个地址在不同设备上可能分别是主地址和备用地址，沿用云端归属并补全资料。
		if e.Before == nil {
			e.After = matchOwner(e.After, owners)
			email = e.After.Email
		} else if owners[email] != "" && owners[email] != email {
			continue
		}
		old := b.People[email]
		p := editPerson(e, old)
		for _, a := range old.Aliases {
			delete(owners, a)
		}
		owners[email] = email
		var aliases []string
		for _, a := range p.Aliases {
			if owners[a] == "" {
				aliases = append(aliases, a)
				owners[a] = email
			}
		}
		p.Aliases = aliases
		b.People[email] = p
		delete(b.Removed, email)
	}
	for email, p := range b.People {
		groups := make([]string, 0, len(p.Groups))
		for _, name := range p.Groups {
			g := matchingName(b.Groups, name)
			if g == "" || groupname.Index(groups, g) >= 0 {
				continue
			}
			groups = append(groups, g)
		}
		p.Groups = sorted(groups)
		b.People[email] = p
	}
	return b.check()
}

func matchOwner(p person, owners map[string]string) person {
	owner := owners[p.Email]
	if owner == "" {
		for _, a := range p.Aliases {
			if owners[a] != "" {
				owner = owners[a]
				break
			}
		}
	}
	if owner != "" && owner != p.Email {
		p.Aliases = sorted(append([]string{p.Email}, p.Aliases...))
		p.Email = owner
	}
	return p
}
