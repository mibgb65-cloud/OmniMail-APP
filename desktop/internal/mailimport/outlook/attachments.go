package outlook

import (
	"bytes"
	"context"
	"errors"
	"mime"
	"path/filepath"
	"strings"

	pst "github.com/msilvoso/go-pst/v6/pkg"
	"omnimail/internal/mailproto"
)

type attachmentBuffer struct {
	data      bytes.Buffer
	ctx       context.Context
	remaining int64
}

func (b *attachmentBuffer) Write(data []byte) (int, error) {
	if err := b.ctx.Err(); err != nil {
		return 0, err
	}
	if int64(len(data)) > b.remaining {
		return 0, errSize
	}
	b.remaining -= int64(len(data))
	return b.data.Write(data)
}

func (p *fields) attachments(ctx context.Context, content *mailproto.BuildMessageInput, item *Item) error {
	count, err := p.msg.GetAttachmentCount()
	if err != nil || count < 0 || count > *p.attachmentsLeft {
		return errors.New("无法读取 PST 附件列表")
	}
	*p.attachmentsLeft -= count
	limit := int64(50 << 20)
	for _, existing := range content.Attachments {
		limit -= int64(len(existing.Data))
	}
	remaining := min(p.left, limit)
	for i := 0; i < count; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		att, err := p.msg.GetAttachment(i)
		if err != nil {
			return errors.New("无法读取 PST 附件")
		}
		if att.IsEmbeddedMessage() {
			child, err := p.embeddedMessage(ctx, att, remaining)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil || child.Skip {
				item.Incomplete = true
				continue
			}
			remaining -= int64(len(child.Raw))
			item.Incomplete = item.Incomplete || child.Incomplete
			if p.embeddedKeys == nil {
				p.embeddedKeys = make(map[int]string)
			}
			p.embeddedKeys[len(content.Attachments)] = child.Key
			content.Attachments = append(content.Attachments, mailproto.OutgoingAttachment{
				Filename: embeddedName(att), MimeType: "message/rfc822", Data: child.Raw,
			})
			continue
		}
		if att.GetAttachMethod() > 1 {
			// 引用外部文件或 OLE 对象时，只保留邮件内已有的内容。
			item.Incomplete = true
			continue
		}
		buf := attachmentBuffer{ctx: ctx, remaining: remaining}
		if _, err = att.WriteTo(&buf); err != nil {
			return errors.New("PST 附件损坏或附件合计超过 50 MB")
		}
		remaining = buf.remaining
		filename := mailproto.SanitizeFilename(first(att.GetAttachLongFilename(), att.GetAttachFilename()))
		mt, _, _ := mime.ParseMediaType(clean(att.GetAttachMimeTag()))
		cid := strings.Trim(clean(att.GetAttachContentId()), "<>")
		if cid != "" && buf.data.Len() > 0 && strings.Contains(content.BodyHTML, "cid:"+cid) {
			content.InlineImages = append(content.InlineImages, mailproto.InlineImage{ContentID: cid, Filename: filename, MimeType: mt, Data: buf.data.Bytes()})
		} else {
			content.Attachments = append(content.Attachments, mailproto.OutgoingAttachment{Filename: filename, MimeType: mt, Data: buf.data.Bytes()})
		}
	}
	return nil
}

// 嵌套邮件共用整封邮件的附件数量和剩余容量，限制异常数据引发的递归。
func (p *fields) embeddedMessage(ctx context.Context, att *pst.Attachment, remaining int64) (Item, error) {
	if p.depth >= 5 || remaining <= 0 {
		return Item{}, errSize
	}
	msg, err := att.GetEmbeddedMessage()
	if err != nil {
		return Item{}, errDamaged
	}
	child := fields{msg: msg, left: remaining, depth: p.depth + 1, attachmentsLeft: p.attachmentsLeft}
	var item Item
	err = child.decodeMessage(ctx, &item)
	return item, err
}

func embeddedName(att *pst.Attachment) string {
	name := first(att.GetAttachLongFilename(), att.GetAttachFilename())
	if name == "" {
		name, _ = att.GetDisplayName()
	}
	ext := filepath.Ext(name)
	if strings.EqualFold(ext, ".msg") || strings.EqualFold(ext, ".eml") {
		name = strings.TrimSuffix(name, ext)
	}
	return mailproto.SanitizeFilename(first(name, "邮件") + ".eml")
}
