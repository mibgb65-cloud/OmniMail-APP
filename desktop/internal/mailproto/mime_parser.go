package mailproto

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
)

type EmailAddress struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ParsedAttachment struct {
	Truncated    bool `json:"-"`
	PartID       string
	Filename     string
	Ext          string
	MimeType     string
	ContentID    string
	IsInline     bool
	Kind         string
	PreviewText  string
	Data         []byte
	RemoteBlobID string
	RemoteSize   int64
}

type ParsedEmail struct {
	MIMEIncomplete       bool `json:"-"`
	RFCMessageID         string
	InReplyTo            string
	References           []string
	Subject              string
	Sender               EmailAddress
	ReplyTo, To, Cc, Bcc []EmailAddress
	SentAt               time.Time
	ReceivedAt           time.Time
	RawHeaders           string
	BodyText             string
	BodyHTML             string
	Attachments          []ParsedAttachment
	RawICS               string
	ICSFilename          string
}

func ParseRawMessage(raw []byte) (*ParsedEmail, error) {
	return parseMessage(raw, false)
}

// ParseCompleteMessage 用于替换已有的邮件。遇到损坏的编码或截断的分段时保留原副本。
func ParseCompleteMessage(raw []byte) (*ParsedEmail, error) {
	return parseMessage(raw, true)
}

func parseMessage(raw []byte, strict bool) (*ParsedEmail, error) {
	rawHdr := ExtractRawHeaderBlock(raw)
	hint := DetectHeaderCharsetHint(rawHdr)
	out := &ParsedEmail{
		RawHeaders: EnsureUTF8HeaderBytes(rawHdr, hint),
		SentAt:     time.Now(),
	}
	mr, err := mail.CreateReader(bytes.NewReader(raw))
	out.MIMEIncomplete = err != nil
	if err != nil && strict {
		return nil, err
	}
	if err != nil && !message.IsUnknownCharset(err) {
		// 极端非标准邮件头降级为纯文本读取，仍尽可能从原始头块恢复主题与发/收件人
		parseEnvelopeHeaders(nil, rawHdr, hint, out)
		out.BodyText = EnsureUTF8HeaderBytes(strings.TrimSpace(extractFallbackBody(raw)), hint)
		return out, nil
	}
	parseEnvelopeHeaders(&mr.Header, rawHdr, hint, out)

	partIndex := 0
	for {
		p, partErr := mr.NextPart()
		if errors.Is(partErr, io.EOF) {
			break
		}
		if partErr != nil {
			if strict {
				return nil, partErr
			}
			out.MIMEIncomplete = true
		}
		if partErr != nil && !message.IsUnknownCharset(partErr) {
			break
		}
		if p == nil {
			continue
		}
		partIndex++
		if strict && partIndex > 8192 {
			return nil, errors.New("邮件分段过多")
		}
		before := len(out.Attachments)
		if err := consumePart(p, partIndex, out, strict); err != nil {
			if strict {
				return nil, err
			}
			out.MIMEIncomplete = true
			if len(out.Attachments) > before {
				out.Attachments[before].Truncated = true
			}
		}
	}
	// 只有一张图片的原件没有可承载图片的 HTML 正文，需在附件区展示。
	if out.BodyHTML == "" && len(out.Attachments) > 0 && strings.TrimSpace(out.BodyText) == "" {
		for i := range out.Attachments {
			out.Attachments[i].IsInline = false
		}
	}
	if out.BodyText == "" && out.BodyHTML != "" {
		out.BodyText = StripHTMLToText(out.BodyHTML)
	}
	return out, nil
}

func parseEnvelopeHeaders(h *mail.Header, rawHdr, hint string, out *ParsedEmail) {
	if h != nil {
		if id, err := h.MessageID(); err == nil {
			out.RFCMessageID = EnsureUTF8HeaderBytes(strings.TrimSpace(id), hint)
		}
		if dt, err := h.Date(); err == nil && !dt.IsZero() {
			out.SentAt = dt
		}
		if refs, err := h.MsgIDList("References"); err == nil {
			out.References = refs
		}
		if irt, err := h.MsgIDList("In-Reply-To"); err == nil && len(irt) > 0 {
			out.InReplyTo = EnsureUTF8HeaderBytes(irt[0], hint)
		}
	}
	sub, sender, replyTo, to, cc := ParseHeaderBlockEnvelope(rawHdr)
	if sub == "" && h != nil {
		if s, err := h.Subject(); err == nil && strings.TrimSpace(s) != "" {
			sub = EnsureUTF8HeaderBytes(strings.TrimSpace(s), hint)
		} else {
			sub = strings.TrimSpace(DecodeHeaderTextWithHint(h.Get("Subject"), hint))
		}
	}
	if sub == "" {
		sub = "（无主题）"
	}
	out.Subject = sub
	if sender.Email == "" && sender.Name == "" && h != nil {
		if list := readAddressList(h, "From", hint); len(list) > 0 {
			sender = list[0]
		}
	}
	out.Sender = sender
	out.ReplyTo = fallbackAddrList(replyTo, h, "Reply-To", hint)
	out.To = fallbackAddrList(to, h, "To", hint)
	out.Cc = fallbackAddrList(cc, h, "Cc", hint)
	out.Bcc = fallbackAddrList(ParseHeaderBlockBcc(rawHdr), h, "Bcc", hint)
}

func fallbackAddrList(cur []EmailAddress, h *mail.Header, key, hint string) []EmailAddress {
	if len(cur) > 0 || h == nil {
		return cur
	}
	return readAddressList(h, key, hint)
}

func readAddressList(h *mail.Header, key, hint string) []EmailAddress {
	if raw := h.Get(key); strings.TrimSpace(raw) != "" {
		if parsed := ParseAddressHeader(raw, hint); len(parsed) > 0 {
			return parsed
		}
	}
	list, err := h.AddressList(key)
	if err != nil || len(list) == 0 {
		return nil
	}
	out := make([]EmailAddress, 0, len(list))
	for _, a := range list {
		out = append(out, finalizeEmailAddress(cleanDisplayName(a.Name, hint), cleanEmailAddr(a.Address)))
	}
	return out
}
