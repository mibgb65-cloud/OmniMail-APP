package foxindex

import (
	"regexp"
	"strings"

	"omnimail/internal/mailimport/content"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

// 同一个邮件编号可能对应不同版本的草稿。只用发件人、发件时间和主题一致的记录补充位置。
func (s *Store) SameEnvelope(a, b uint32) bool {
	if s.senders[a] != s.senders[b] || s.sent[a].IsZero() || !s.sent[a].Equal(s.sent[b]) {
		return false
	}
	first, err := s.subject.read(a, 128<<10, true)
	if err != nil {
		return false
	}
	second, err := s.subject.read(b, 128<<10, true)
	return err == nil && content.SameSubject(first, second)
}

// MatchesOriginal 在读取原件后再次核实本机的有效记录。单凭 UID 或邮件编号不能替换已有内容。
func (s *Store) MatchesOriginal(id uint32, p *mailproto.ParsedEmail) bool {
	state, err := s.State(id)
	if err != nil || p == nil || state.MessageID != p.RFCMessageID || s.sent[id].IsZero() || s.sent[id].Unix() != p.SentAt.Unix() {
		return false
	}
	if p.Sender.Email == "" || !strings.EqualFold(s.email(s.senders[id]), p.Sender.Email) {
		return false
	}
	subject, err := s.subject.read(id, 128<<10, true)
	if err != nil {
		return false
	}
	if strings.TrimSpace(subject) == "" {
		subject = "（无主题）"
	}
	if !content.SameSubject(subject, p.Subject) {
		return false
	}
	body, err := s.bodyText(id)
	if err != nil || !content.MatchesText(body, p.BodyText, p.BodyHTML) {
		return false
	}
	if !s.recipientsMatch(id, p.To) {
		return false
	}
	return s.matchesParts(id, p)
}

// 部分邮件的地址列表被客户端截短或重排。两边至少应有一个可核实的共同收件人。
func (s *Store) recipientsMatch(id uint32, to []mailproto.EmailAddress) bool {
	addresses := make(map[string]bool, len(to))
	for _, recipient := range to {
		if recipient.Email != "" {
			addresses[strings.ToLower(recipient.Email)] = true
		}
	}
	found := false
	for _, ref := range s.to[id] {
		if email := s.email(ref); email != "" {
			if addresses[strings.ToLower(email)] {
				return true
			}
			found = true
		}
	}
	return !found && len(addresses) == 0
}

var nestedType = regexp.MustCompile(`(?i)content-type:[ \t]*message/rfc822\b`)

// 索引会列出附件邮件内部的部件。外层要保留该邮件本身，以及出现在它之前的文件和图片。
func outerPartHeaders(raw []byte) ([]byte, bool) {
	if loc := nestedType.FindIndex(raw); loc != nil {
		return raw[:loc[0]], true
	}
	return raw, false
}

var cachedCID = regexp.MustCompile(`(?i)content-id:[ \t]*<([^<>\r\n\x00]{1,900})>`)
var cachedType = regexp.MustCompile(`(?i)content-type:[ \t]*((?:application|image|video|audio)/[a-z0-9.+_-]+)`)

// 还原时核对索引里的文件类型和内嵌图编号，避免用一张签名图顶替缺失的附件。
func (s *Store) matchesParts(id uint32, p *mailproto.ParsedEmail) bool {
	indexed := s.attachments[id]
	raw, err := s.mime.bytes(id, 512<<10)
	if _, indexed := s.mime.spans[id]; indexed && err != nil {
		return false
	}
	_, expected := expectedParts(raw, indexed)
	if !content.CompleteParts(p, expected) {
		return false
	}
	files := 0
	cids, types := make(map[string]bool), make(map[string]int)
	for _, a := range p.Attachments {
		if !a.IsInline {
			files++
		}
		cids[security.NormalizeContentID(a.ContentID)] = true
		types[strings.ToLower(a.MimeType)]++
	}
	if files < indexed {
		return false
	}
	raw, nested := outerPartHeaders(raw)
	if nested && types["message/rfc822"] == 0 {
		return false
	}
	for _, match := range cachedCID.FindAllSubmatch(raw, 4097) {
		if !cids[security.NormalizeContentID(string(match[1]))] {
			return false
		}
	}
	for _, match := range cachedType.FindAllSubmatch(raw, 4097) {
		kind := strings.ToLower(string(match[1]))
		if kind != "application/octet-stream" {
			types[kind]--
			if types[kind] < 0 {
				return false
			}
		}
	}
	return true
}
