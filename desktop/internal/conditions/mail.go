package conditions

import (
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
)

type Queryer interface{ QueryRow(string, ...any) *sql.Row }

func (v Values) Time(at time.Time) {
	day := int(at.Weekday())
	v.Number("weekday", int64(day))
	v.Number("hour", int64(at.Hour()))
	period := "off_hours"
	if day == 0 || day == 6 {
		period = "weekend"
	} else if at.Hour() >= 9 && at.Hour() < 18 {
		period = "business"
	}
	v.Set("when", period)
}

func (v Values) Contact(db Queryer, email string, recipient bool) error {
	// v38 起别名以完整的小写地址存储，历史邮件的地址可能仍有大写字母。
	email = strings.ToLower(strings.TrimSpace(email))
	var company, groups, id string
	var vip bool
	err := db.QueryRow(`SELECT id,company,groups_json,is_vip FROM contacts WHERE id IN (
 SELECT id FROM contacts WHERE email=? COLLATE NOCASE UNION SELECT contact_id FROM contact_aliases WHERE email=?) LIMIT 1`, email, email).Scan(&id, &company, &groups, &vip)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	var names []string
	if err == nil {
		if err = json.Unmarshal([]byte(groups), &names); err != nil {
			return err
		}
	}
	if recipient {
		v["recipient_group"] = append(v["recipient_group"], names...)
		return nil
	}
	v.Set("company", company)
	v.Flag("vip", vip)
	v["contact_group"] = names
	v.Set("contact", id)
	return nil
}

func (v Values) Sender(name, email string) {
	email = strings.TrimSpace(email)
	_, domain, _ := strings.Cut(email, "@")
	v.Set("sender_email", email)
	v.Set("sender_domain", domain)
	v.Set("sender", name+" "+email)
	v["from"] = v["sender"]
}

func addresses(list []mailproto.EmailAddress) []string {
	var out []string
	for _, a := range list {
		out = append(out, strings.ToLower(strings.TrimSpace(a.Email)))
	}
	return out
}

func (v Values) Attachments(list []mailproto.ParsedAttachment) {
	var size int64
	v["attachment_name"] = nil
	v["attachment_ext"] = nil
	for _, a := range list {
		if a.IsInline {
			continue
		}
		v["attachment_name"] = append(v["attachment_name"], a.Filename)
		v["attachment_ext"] = append(v["attachment_ext"], strings.TrimPrefix(strings.ToLower(a.Ext), "."))
		size += max(a.RemoteSize, int64(len(a.Data)))
	}
	count := len(v["attachment_ext"])
	v.Number("attachment_count", int64(count))
	v.Number("attachment_size", size)
	v.Flag("has_attachment", count > 0)
}

func Mail(db Queryer, account string, p *mailproto.ParsedEmail, nodes []Condition, at time.Time) (Values, error) {
	return messageValues(db, account, p, nodes, at, "")
}

func messageValues(db Queryer, account string, p *mailproto.ParsedEmail, nodes []Condition, at time.Time, own string) (Values, error) {
	v := Values{}
	v.Time(at)
	v.Set("account", account)
	v.Sender(p.Sender.Name, p.Sender.Email)
	v.Set("subject", p.Subject)
	v.Set("body", p.BodyText)
	v["to"] = addresses(p.To)
	v["cc"] = addresses(p.Cc)
	v["bcc"] = addresses(p.Bcc)
	v["recipient"] = slices.Concat(v["to"], v["cc"], v["bcc"])
	v.Number("participant_count", int64(len(v["recipient"])+1))
	v.Attachments(p.Attachments)
	if Uses(nodes, "language") {
		v.Set("language", language(p))
	}
	if Uses(nodes, "company", "vip", "contact_group", "contact") {
		if err := v.Contact(db, p.Sender.Email, false); err != nil {
			return nil, err
		}
	}
	if Uses(nodes, "recipient_group") {
		v["recipient_group"] = nil
		for _, email := range v["recipient"] {
			if err := v.Contact(db, email, true); err != nil {
				return nil, err
			}
		}
	}
	if Uses(nodes, "direct", "cc_only") {
		if own == "" {
			if err := db.QueryRow(`SELECT lower(email) FROM accounts WHERE id=?`, account).Scan(&own); err != nil {
				return nil, err
			}
		}
		direct := slices.Contains(v["to"], strings.ToLower(own))
		v.Flag("direct", direct)
		v.Flag("cc_only", !direct && slices.Contains(v["cc"], strings.ToLower(own)))
	}
	v.Classify(p, mailsignal.IsAutomatedMailSignal(p.Sender.Email, p.RawHeaders, p.BodyText, p.BodyHTML))
	return v, nil
}

func (v Values) Classify(p *mailproto.ParsedEmail, automated bool) {
	subject := strings.ToLower(strings.TrimSpace(p.Subject))
	forward := strings.HasPrefix(subject, "fw:") || strings.HasPrefix(subject, "fwd:") || strings.HasPrefix(subject, "转发:") || strings.HasPrefix(subject, "转发：")
	v.Flag("reply", p.InReplyTo != "" && !forward)
	v.Flag("forward", forward)
	v.Flag("automated", automated)
	v.Flag("invitation", p.RawICS != "")
	kind := "personal"
	headers := strings.ToLower(p.RawHeaders)
	switch {
	case p.RawICS != "":
		kind = "meeting"
	case strings.Contains(headers, "list-unsubscribe:") || strings.Contains(headers, "precedence: bulk"):
		kind = "marketing"
	case automated:
		kind = "automated"
	}
	v.Set("kind", kind)
}

// 优先尊重发件端的语言声明。缺少声明时只按文字系统做本地粗分。
func language(p *mailproto.ParsedEmail) string {
	for _, line := range strings.Split(p.RawHeaders, "\n") {
		key, val, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(key, "Content-Language") {
			lang, _, _ := strings.Cut(strings.TrimSpace(val), "-")
			return strings.ToLower(lang)
		}
	}
	han, latin := 0, 0
	for i, r := range p.Subject + " " + p.BodyText {
		if i > 6000 {
			break
		}
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			return "ja"
		case unicode.Is(unicode.Hangul, r):
			return "ko"
		case unicode.Is(unicode.Han, r):
			han++
		case unicode.Is(unicode.Latin, r):
			latin++
		}
	}
	if han > 0 && han*3 >= latin {
		return "zh"
	}
	if latin > 0 {
		return "en"
	}
	return "und"
}
