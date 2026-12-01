package chatview

import (
	"database/sql"
	"encoding/json"
	"hash/fnv"
	"regexp"
	"strings"
	"time"
	"unicode"

	"omnimail/internal/contacts"
)

var (
	chatAvatarTones = []string{"blue", "indigo", "emerald", "amber", "slate", "rose"}
	reListUnsubHdr  = regexp.MustCompile(`(?im)^list-unsubscribe\s*:`)
	reAutoSubHdr    = regexp.MustCompile(`(?im)^auto-submitted\s*:\s*auto-`)
)

type accountMeta struct {
	id    string
	tag   string
	name  string
	email string
}

type contactProfile struct {
	id           string
	name         string
	primaryEmail string
	aliases      []string
	company      string
	title        string
	groups       []string
	vip          bool
	blocked      bool
	userEdited   bool
}

type identityIndex struct {
	selfEmails     map[string]accountMeta
	accountByID    map[string]accountMeta
	contactByID    map[string]*contactProfile
	emailToContact map[string]*contactProfile
	vipContacts    []*contactProfile
}

func loadIdentityIndex(db *sql.DB) *identityIndex {
	idx := &identityIndex{
		selfEmails:     make(map[string]accountMeta),
		accountByID:    make(map[string]accountMeta),
		contactByID:    make(map[string]*contactProfile),
		emailToContact: make(map[string]*contactProfile),
	}
	if db == nil {
		return idx
	}

	if aRows, err := db.Query(`SELECT id, short_tag, COALESCE(NULLIF(sender_name,''), name), LOWER(TRIM(email)) FROM accounts`); err == nil {
		for aRows.Next() {
			var a accountMeta
			if aRows.Scan(&a.id, &a.tag, &a.name, &a.email) == nil {
				idx.accountByID[a.id] = a
				if a.email != "" {
					idx.selfEmails[a.email] = a
				}
			}
		}
		_ = aRows.Close()
	}

	const aliasJSON = `COALESCE((SELECT json_group_array(LOWER(TRIM(ca.email))) FROM contact_aliases ca WHERE ca.contact_id=c.id), '[]')`
	cRows, err := db.Query(`
		SELECT c.id, c.name, LOWER(TRIM(c.email)), c.company, c.title, c.groups_json,
		       c.is_vip, c.is_blocked, c.user_edited, ` + aliasJSON + `
		FROM contacts c
		ORDER BY c.is_vip DESC, c.mail_count DESC, c.last_contact_at DESC
	`)
	if err != nil {
		return idx
	}
	defer cRows.Close()

	for cRows.Next() {
		p := &contactProfile{}
		var grpJ, aliasJ string
		var vipI, blkI, editI int
		if cRows.Scan(&p.id, &p.name, &p.primaryEmail, &p.company, &p.title, &grpJ, &vipI, &blkI, &editI, &aliasJ) != nil {
			continue
		}
		_ = json.Unmarshal([]byte(grpJ), &p.groups)
		_ = json.Unmarshal([]byte(aliasJ), &p.aliases)
		if p.groups == nil {
			p.groups = []string{}
		}
		if p.aliases == nil {
			p.aliases = []string{}
		}
		p.vip = vipI != 0
		p.blocked = blkI != 0
		p.userEdited = editI != 0
		idx.contactByID[p.id] = p
		if p.primaryEmail != "" {
			idx.emailToContact[p.primaryEmail] = p
		}
		for _, al := range p.aliases {
			if clean := strings.ToLower(strings.TrimSpace(al)); clean != "" {
				idx.emailToContact[clean] = p
			}
		}
		if p.vip && !p.blocked {
			idx.vipContacts = append(idx.vipContacts, p)
		}
	}
	return idx
}

func (idx *identityIndex) isSelf(email string) bool {
	_, ok := idx.selfEmails[strings.ToLower(strings.TrimSpace(email))]
	return ok
}

func (idx *identityIndex) resolveBadge(rawEmail, rawName string) ChatMemberBadgeDTO {
	email := strings.ToLower(strings.TrimSpace(rawEmail))
	name := strings.TrimSpace(rawName)
	if self, ok := idx.selfEmails[email]; ok {
		if name == "" {
			name = self.name
		}
		avTxt, avTone := deriveAvatar(name, email)
		return ChatMemberBadgeDTO{Name: name, Email: email, AvatarText: avTxt, AvatarTone: avTone, IsSelf: true}
	}
	if c, ok := idx.emailToContact[email]; ok {
		name = c.name
		avTxt, avTone := deriveAvatar(c.name, c.primaryEmail)
		return ChatMemberBadgeDTO{Name: name, Email: email, AvatarText: avTxt, AvatarTone: avTone}
	}
	if name == "" && strings.Contains(email, "@") {
		name = email[:strings.IndexByte(email, '@')]
	}
	avTxt, avTone := deriveAvatar(name, email)
	return ChatMemberBadgeDTO{Name: name, Email: email, AvatarText: avTxt, AvatarTone: avTone}
}

func isAutomatedMessage(senderEmail, rawHeaders string) bool {
	if contacts.IsAutomatedAddress(senderEmail) {
		return true
	}
	if rawHeaders == "" {
		return false
	}
	return reListUnsubHdr.MatchString(rawHeaders) || reAutoSubHdr.MatchString(rawHeaders)
}

func deriveAvatar(name, email string) (string, string) {
	seed := strings.TrimSpace(name)
	if seed == "" {
		seed = strings.TrimSpace(email)
	}
	av := "?"
	for _, r := range seed {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			av = strings.ToUpper(string(r))
			break
		}
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(email))))
	return av, chatAvatarTones[int(h.Sum32())%len(chatAvatarTones)]
}

func formatChatTimes(unixMs int64) (string, string) {
	if unixMs <= 0 {
		return "", ""
	}
	t := time.UnixMilli(unixMs)
	now := time.Now()
	full := t.Format("2006-01-02 15:04")
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04"), full
	}
	if t.Year() == now.Year() {
		return t.Format("01-02"), full
	}
	return t.Format("2006/01"), full
}
