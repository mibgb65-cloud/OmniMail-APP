package mailmaster

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"
	"time"

	gomail "github.com/emersion/go-message/mail"
	"omnimail/internal/contactval"
	"omnimail/internal/mailproto"
)

func (m metadata) header(when time.Time, id string) gomail.Header {
	var h gomail.Header
	if !when.IsZero() {
		h.SetDate(when)
	}
	h.SetSubject(strings.Join(strings.Fields(m.subject), " "))
	for _, field := range [][2]string{{"From", m.from}, {"To", m.to}, {"Cc", m.cc}, {"Bcc", m.bcc}, {"Reply-To", m.replyTo}} {
		if values := addresses(field[1]); len(values) > 0 {
			h.SetAddressList(field[0], values)
		}
	}
	if refs := messageIDs(m.references); len(refs) > 0 {
		h.SetMsgIDList("References", refs)
	}
	if replies := messageIDs(m.inReplyTo); len(replies) > 0 {
		h.SetMsgIDList("In-Reply-To", replies)
	}
	h.SetMessageID(id)
	return h
}

func (m metadata) stableID() string {
	if id := mailproto.ArchiveMessageID(m.messageID); id != "" {
		return id
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d/%d/%s/%s/%s", m.id, m.stamp, m.from, m.to, m.subject)))
	return fmt.Sprintf("mailmaster.%x@omnimail.invalid", sum[:16])
}

func messageIDs(value string) []string {
	if value == "" || len(value) > 1<<20 {
		return nil
	}
	var list []string
	if json.Unmarshal([]byte(value), &list) != nil {
		list = []string{value}
	}
	var ids []string
	for _, entry := range list {
		if id := mailproto.ArchiveMessageID(entry); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func addresses(value string) []*mail.Address {
	if value == "" || len(value) > 1<<20 {
		return nil
	}
	var parts []json.RawMessage
	if json.Unmarshal([]byte(value), &parts) != nil {
		parts = []json.RawMessage{[]byte(value)}
	}
	var out []*mail.Address
	for _, part := range parts {
		// 邮箱大师 5 将收件人对象再次编码成数组中的 JSON 字符串。
		var nested string
		if json.Unmarshal(part, &nested) == nil {
			part = []byte(nested)
		}
		var field struct{ Mail, Name, Email string }
		if json.Unmarshal(part, &field) != nil {
			a, err := mail.ParseAddress(string(part))
			if err != nil {
				continue
			}
			field.Mail, field.Name = a.Address, a.Name
		}
		if field.Mail == "" {
			field.Mail = field.Email
		}
		if addr, ok := contactval.NormalizeEmail(field.Mail); ok {
			out = append(out, &mail.Address{Address: addr, Name: strings.Join(strings.Fields(field.Name), " ")})
		}
	}
	return out
}
