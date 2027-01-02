package mailproto

import (
	"bytes"
	"errors"
	"io"

	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
)

// MIME 头和内容来自同一个 IMAP 分段。延迟下载的附件只含 MIME 头。
type IMAPPart struct {
	Header, Body []byte
	RemoteID     string
	Size         int64
}

func ParseIMAPParts(header []byte, parts []IMAPPart) (*ParsedEmail, error) {
	parsed, err := ParseRawMessage(header)
	if err != nil {
		return nil, err
	}
	for idx, part := range parts {
		reader, err := mail.CreateReader(io.MultiReader(bytes.NewReader(part.Header), bytes.NewReader(part.Body)))
		if err != nil && !message.IsUnknownCharset(err) {
			return nil, err
		}
		p, err := reader.NextPart()
		if err != nil && !message.IsUnknownCharset(err) {
			return nil, err
		}
		if p == nil {
			return nil, errors.New("无法读取邮件分段")
		}
		before := len(parsed.Attachments)
		consumePart(p, idx+1, parsed, false)
		if part.RemoteID != "" {
			if len(parsed.Attachments) != before+1 {
				return nil, errors.New("附件结构与邮件头不一致")
			}
			att := &parsed.Attachments[before]
			att.RemoteBlobID = part.RemoteID
			att.RemoteSize = part.Size
		}
	}
	if parsed.BodyText == "" && parsed.BodyHTML != "" {
		parsed.BodyText = StripHTMLToText(parsed.BodyHTML)
	}
	return parsed, nil
}
