package foxindex

import (
	"net/mail"
	"strings"
	"time"

	gomail "github.com/emersion/go-message/mail"
	"omnimail/internal/contactval"
	"omnimail/internal/mailproto"
)

type Message struct {
	Raw            []byte
	MessageID      string
	Received       time.Time
	HasAttachments bool
	HasHTML        bool
	ExpectedParts  int
	UID, Validity  uint32
	Unread         bool
	Label          string
}

// 文本表可能保留已删除的内容。仅接受本账号中原文件仍在且有效编号和时间索引一致的记录。
func (s *Store) State(id uint32) (Message, error) {
	var msg Message
	ref, live := s.messageIDs[id]
	_, hasSender := s.senders[id]
	sent, hasSent := s.sent[id]
	received, hasReceived := s.received[id]
	if !live || !hasSender || !hasSent || !hasReceived || s.boxes.all != nil && !s.boxes.all[id] {
		return msg, errIndex
	}
	if received.IsZero() {
		received = sent
	}
	if received.IsZero() {
		return msg, errIndex
	}
	msg.Received = received
	msg.MessageID = s.messageID(ref)
	if msg.MessageID == "" {
		return msg, errIndex
	}
	msg.Unread = s.boxes.unread[id]
	location := s.locations[id]
	msg.UID, msg.Validity = location.uid, location.validity
	msg.Label = s.boxes.preferred[ref]
	if msg.Label == "" {
		msg.Label = s.boxes.label(id)
	}
	return msg, nil
}

// POP 账户可能没有正文索引。仅对当前邮件列表中的记录按信封查找，损坏的索引仍需拒绝。
func (s *Store) bodyText(id uint32) (string, error) {
	if s.body.file == nil && s.boxes.all[id] {
		return "", nil
	}
	if _, ok := s.body.spans[id]; !ok && s.locations[id].validity != 0 && s.locations[id].uid != 0 {
		return "", nil
	}
	return s.body.read(id, 16<<20, true)
}

func (s *Store) Details(id uint32) (Message, error) {
	msg, err := s.State(id)
	if err == nil {
		msg.HasAttachments, msg.ExpectedParts, msg.HasHTML = s.mime.parts(id, s.attachments[id])
	}
	return msg, err
}

func (s *Store) Read(id uint32) (Message, error) {
	msg, err := s.Details(id)
	if err != nil {
		return msg, err
	}
	sent := s.sent[id]
	if sent.IsZero() {
		sent = msg.Received
	}
	body, err := s.bodyText(id)
	if err != nil {
		return msg, err
	}
	if strings.TrimSpace(body) == "" {
		return msg, nil
	}
	subject, err := s.subject.read(id, 128<<10, true)
	if err != nil {
		return msg, err
	}
	var h gomail.Header
	h.SetMessageID(msg.MessageID)
	h.SetDate(sent)
	h.SetSubject(clean(subject))
	if parent, ok := s.parents[s.messageIDs[id]]; ok {
		if inReplyTo := s.messageID(parent); inReplyTo != "" && inReplyTo != msg.MessageID {
			h.SetMsgIDList("In-Reply-To", []string{inReplyTo})
		}
	}
	names := s.displayNames(id, subject)
	s.setAddresses(&h, "From", []uint32{s.senders[id]}, names)
	s.setAddresses(&h, "To", s.to[id], names)
	s.setAddresses(&h, "Cc", s.cc[id], names)
	s.setAddresses(&h, "Bcc", s.bcc[id], names)
	msg.Raw, err = mailproto.BuildArchivedMIME(h, mailproto.BuildMessageInput{BodyText: body})
	return msg, err
}

func (s *Store) messageID(ref uint32) string {
	value, err := s.ids.read(ref, 4096, false)
	if err != nil {
		return ""
	}
	return mailproto.ArchiveMessageID(value)
}

func (s *Store) email(id uint32) string {
	if address, ok := s.mailboxes[id]; ok {
		return address
	}
	raw, err := s.emails.read(id, 1024, false)
	if err != nil {
		return ""
	}
	address, _ := contactval.NormalizeEmail(raw)
	s.mailboxes[id] = address
	return address
}

func (s *Store) setAddresses(h *gomail.Header, key string, ids []uint32, names map[string]string) {
	var list []*mail.Address
	for _, id := range ids {
		if email := s.email(id); email != "" {
			list = append(list, &mail.Address{Address: email, Name: names[email]})
		}
	}
	if len(list) > 0 {
		h.SetAddressList(key, list)
	}
}

func clean(value string) string { return strings.Join(strings.Fields(value), " ") }

// 扩展文本按行列出姓名和邮箱。只为收发件人索引已经确认的地址补充显示名。
func (s *Store) displayNames(id uint32, subject string) map[string]string {
	value, err := s.extra.read(id, 1<<20, true)
	if err != nil || !strings.HasPrefix(value, subject) {
		return nil
	}
	parts := strings.Split(strings.TrimPrefix(value, subject), "\r\n")
	names := make(map[string]string)
	for i := 1; i < len(parts); i++ {
		if !strings.Contains(parts[i], "@") || len(parts[i]) > 254 {
			continue
		}
		name := parts[i-1]
		if name == "" || len(name) > 512 || strings.Contains(name, "@") {
			continue
		}
		names[strings.ToLower(parts[i])] = clean(name)
	}
	return names
}
