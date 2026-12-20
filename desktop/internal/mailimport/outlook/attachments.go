package outlook

import (
	"bytes"
	"context"
	"errors"
	"mime"
	"strings"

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

func (p *fields) attachments(ctx context.Context, content *mailproto.BuildMessageInput) error {
	count, err := p.msg.GetAttachmentCount()
	if err != nil || count > 4096 {
		return errors.New("无法读取 PST 附件列表")
	}
	remaining := min(p.left, 50<<20)
	for i := 0; i < count; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		att, err := p.msg.GetAttachment(i)
		if err != nil {
			return errors.New("无法读取 PST 附件")
		}
		if att.GetAttachMethod() > 1 {
			return errors.New("PST 包含暂不支持的嵌入对象或外部链接附件")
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
