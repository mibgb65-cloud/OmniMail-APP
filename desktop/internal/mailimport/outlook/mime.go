package outlook

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"strings"
	"time"
	"unicode"

	gomail "github.com/emersion/go-message/mail"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
)

func (p *fields) build(ctx context.Context, item *Item, hasAttachments bool, maxBytes int64) error {
	hdr := p.headers(item.Received)
	content := mailproto.BuildMessageInput{BodyText: p.text(0x1000), BodyHTML: p.html()}
	if p.err != nil {
		return p.err
	}
	if hdr.Get("Message-ID") == "" && importpath.OutlookSyncLog(item.Path) && content.BodyText == "" && content.BodyHTML == "" && !hasAttachments {
		// Outlook 的本机同步日志用富文本记事，没有可投递的邮件编号。
		item.Skip = true
		return nil
	}
	if content.BodyText == "" && content.BodyHTML == "" {
		body, err := p.richText()
		if err != nil {
			return err
		}
		if body != "" {
			content.BodyText = "此邮件使用 Outlook 富文本格式，请打开附件中的“正文.rtf”。"
			content.Attachments = append(content.Attachments, mailproto.OutgoingAttachment{Filename: "正文.rtf", MimeType: "application/rtf", Data: []byte(body)})
		}
	}
	if hasAttachments {
		if err := p.attachments(ctx, &content, item); err != nil {
			return err
		}
	}
	return item.encode(hdr, content, p.embeddedKeys, maxBytes)
}

func (item *Item) encode(hdr gomail.Header, content mailproto.BuildMessageInput, embedded map[int]string, maxBytes int64) error {
	if item.Incomplete && content.BodyText == "" && content.BodyHTML == "" && len(content.Attachments)+len(content.InlineImages) == 0 {
		return errors.New("无法读取 Outlook 邮件中的附件")
	}
	// 先按原始字段计算指纹，旧版保存的同一封邮件也能在复导时识别。
	item.Key = fingerprint(hdr, content, embedded)
	id := mailproto.ArchiveMessageID(hdr.Get("Message-ID"))
	if id == "" {
		id = "pst." + item.Key + "@omnimail.invalid"
	}
	if hdr.Get("Message-ID") != "<"+id+">" {
		hdr.SetMessageID(id)
	}
	raw, err := mailproto.BuildArchivedMIME(hdr, content)
	if err != nil {
		return errors.New("无法重建 PST 邮件或附件超过上限")
	}
	if int64(len(raw)) > maxBytes {
		return errSize
	}
	item.Raw = raw
	return nil
}

// MIME 边界是随机的，使用转换前的字段建立稳定指纹，补传时仅认领同一来源的邮件。
func fingerprint(h gomail.Header, content mailproto.BuildMessageInput, embedded map[int]string) string {
	digest := sha256.New()
	add := func(s string) { fmt.Fprintf(digest, "%d:", len(s)); io.WriteString(digest, s) }
	for _, key := range []string{"Message-ID", "Date", "From", "To", "Cc", "Reply-To", "Subject", "References", "In-Reply-To"} {
		add(h.Get(key))
	}
	add(content.BodyText)
	add(content.BodyHTML)
	for i, att := range content.Attachments {
		add(att.Filename)
		add(att.MimeType)
		if key := embedded[i]; key != "" {
			add("eml:" + key)
			continue
		}
		sum := sha256.Sum256(att.Data)
		digest.Write(sum[:])
	}
	for _, img := range content.InlineImages {
		add(img.Filename)
		add(img.MimeType)
		add(img.ContentID)
		sum := sha256.Sum256(img.Data)
		digest.Write(sum[:])
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s))
}

func first(values ...string) string {
	for _, v := range values {
		if s := clean(v); s != "" {
			return s
		}
	}
	return ""
}

// 仅拷贝信封及会话相关字段。传输签名、密送和已有 MIME 描述不适用于重建后的原件。
func (p *fields) headers(received time.Time) gomail.Header {
	var src mail.Header
	raw := p.text(0x007d)
	if msg, err := mail.ReadMessage(strings.NewReader(raw + "\r\n\r\n")); err == nil {
		src = msg.Header
	}
	var h gomail.Header
	for _, k := range []string{"From", "To", "Cc", "Reply-To"} {
		if v := clean(src.Get(k)); v != "" {
			h.Set(k, v)
		}
	}
	if h.Get("From") == "" {
		address := first(p.text(0x5d01), p.text(0x0c1f), p.text(0x0065))
		name := first(p.text(0x0c1a), p.text(0x0042))
		if a, err := mail.ParseAddress(address); err == nil {
			a.Name = name
			h.SetAddressList("From", []*mail.Address{a})
		} else if name != "" {
			h.SetText("From", name)
		}
	}
	for key, id := range map[string]uint16{"To": 0x0e04, "Cc": 0x0e03} {
		if h.Get(key) == "" {
			if display := clean(p.text(id)); display != "" {
				h.SetText(key, strings.ReplaceAll(display, ";", ","))
			}
		}
	}
	sent, err := src.Date()
	if err != nil {
		sent = p.date(0x0039)
	}
	if sent.IsZero() {
		sent = received
	}
	if !sent.IsZero() {
		h.SetDate(sent)
	}
	subject := p.text(0x0037)
	if len(subject) > 1 && subject[0] == 1 {
		subject = subject[2:]
	}
	h.SetSubject(first(subject, mailproto.DecodeHeaderText(src.Get("Subject")), p.text(0x0e1d)))
	id := strings.Trim(first(src.Get("Message-ID"), p.text(0x1035)), "<>")
	if len(id) <= 900 && strings.Contains(id, "@") && !strings.ContainsAny(id, " <>\t") {
		h.SetMessageID(id)
	}
	for key, prop := range map[string]uint16{"References": 0x1039, "In-Reply-To": 0x1042} {
		if v := first(src.Get(key), p.text(prop)); v != "" {
			h.Set(key, v)
		}
	}
	return h
}
