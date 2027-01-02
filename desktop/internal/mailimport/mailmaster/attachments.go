package mailmaster

import (
	"context"
	"mime"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

var errAttachment = apperr.New(apperr.CodeInvalidInput, "无法读取邮件附件")

type attachment struct {
	id, size                            int64
	transferred                         *int64
	kind                                int
	path, name, mimeType, encoding, cid string
}

// 内嵌图也存放在附件表中，但不会设置 HasAttachments。保留可用的正文和已下载的附件。
func (s *store) attachments(ctx context.Context, m metadata, msg *mailproto.BuildMessageInput) (bool, error) {
	if s.partQuery == "" {
		return m.attachments, nil
	}
	parts, err := s.attachmentList(ctx, "MailId=? ORDER BY LocalId LIMIT 4097", m.id)
	if err != nil {
		return false, err
	}
	left := int64(50 << 20)
	missing := false
	seen := make(map[string]bool)
	for _, a := range parts {
		data, err := s.readAttachment(a, left)
		if err == nil && len(data) == 0 && validCID(a.cid) && mailproto.ArchiveMessageID(m.messageID) != "" {
			data, err = s.readOtherCopy(ctx, m, a, left)
		}
		if err != nil {
			return false, err
		}
		if len(data) == 0 {
			missing = true
			continue
		}
		left -= int64(len(data))
		name := mailproto.SanitizeFilename(a.name)
		mt, _, _ := mime.ParseMediaType(a.mimeType)
		cid := strings.Trim(strings.TrimSpace(a.cid), "<>")
		if a.kind == 1 && validCID(cid) && !seen[cid] && strings.Contains(msg.BodyHTML, "cid:"+cid) {
			seen[cid] = true
			msg.InlineImages = append(msg.InlineImages, mailproto.InlineImage{ContentID: cid, Filename: name, MimeType: mt, Data: data})
		} else {
			msg.Attachments = append(msg.Attachments, mailproto.OutgoingAttachment{Filename: name, MimeType: mt, Data: data})
		}
	}
	return missing || len(parts) == 0 && m.attachments, nil
}

func (s *store) attachmentList(ctx context.Context, condition string, args ...any) ([]attachment, error) {
	rows, err := s.mail.QueryContext(ctx, s.partQuery+condition, args...)
	if err != nil {
		return nil, errAttachment
	}
	defer rows.Close()
	var list []attachment
	for rows.Next() {
		var a attachment
		if len(list) >= 4096 || rows.Scan(&a.id, &a.path, &a.name, &a.mimeType, &a.size, &a.encoding, &a.cid, &a.transferred, &a.kind) != nil {
			return nil, errAttachment
		}
		list = append(list, a)
	}
	if rows.Err() != nil {
		return nil, errAttachment
	}
	return list, nil
}

// 同一邮件在多个文件夹中可能只下载了一份图片。仅从本账号中标识和邮件头均匹配的副本补齐。
func (s *store) readOtherCopy(ctx context.Context, m metadata, part attachment, left int64) ([]byte, error) {
	const condition = `MailId IN (SELECT LocalId FROM MailMeta WHERE MessageId=? AND LocalId<>? AND coalesce(Deleted,0)=0
 AND coalesce(nullif(OrigDate,0),ReceivedDate,0)=? AND coalesce(nullif(Froms,''), Sender,'')=? AND coalesce(Subject,'')=?)
 AND ContentId=? AND Size=? AND length(LocalPath)>0 LIMIT 8`
	copies, err := s.attachmentList(ctx, condition, m.messageID, m.id, m.stamp, m.from, m.subject, part.cid, part.size)
	if err != nil {
		return nil, err
	}
	for _, copy := range copies {
		if copy.name == part.name && copy.mimeType == part.mimeType && copy.kind == part.kind {
			data, err := s.readAttachment(copy, left)
			if err != nil || len(data) > 0 {
				return data, err
			}
		}
	}
	return nil, nil
}

func validCID(cid string) bool {
	if len(cid) == 0 || len(cid) > 900 || strings.ContainsAny(cid, "<>") {
		return false
	}
	for _, r := range cid {
		if r < 33 || r > 126 {
			return false
		}
	}
	return true
}
