package mailmaster

import (
	"context"
	"strconv"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/mailproto"
)

type Item struct {
	OriginalFolder          string
	UID, Validity           uint32
	ID                      int64
	MessageID               string
	MissingBody, Incomplete bool
	Label                   string
	Raw                     []byte
	When                    time.Time
	Read, Starred, Deleted  bool
	Err                     error
}

type metadata struct {
	remoteID                                 string
	id, stamp                                int64
	bcc, replyTo, references, inReplyTo      string
	subject, from, to, cc, messageID, folder string
	unread, starred, deleted, attachments    bool
}

func Walk(ctx context.Context, pair *clients.DatabasePair, maxBytes int64, visit func(Item)) error {
	var s store
	defer s.close()
	if err := s.open(ctx, pair); err != nil {
		return err
	}
	folders := s.folders(ctx)
	var last int64
	for {
		rows, err := s.mail.QueryContext(ctx, s.metaQuery, last)
		if err != nil {
			return errStore
		}
		var page []metadata
		for rows.Next() {
			var m metadata
			err = rows.Scan(&m.id, &m.stamp, &m.subject, &m.from, &m.to, &m.cc, &m.messageID, &m.folder, &m.unread, &m.starred, &m.deleted, &m.attachments,
				&m.bcc, &m.replyTo, &m.references, &m.inReplyTo, &m.remoteID)
			if err != nil || m.id <= last {
				rows.Close()
				return errStore
			}
			last = m.id
			page = append(page, m)
		}
		rows.Close()
		if rows.Err() != nil {
			return errStore
		}
		for _, m := range page {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			item := Item{ID: m.id, Read: !m.unread, Starred: m.starred, Deleted: m.deleted, Label: folders.path(m)}
			if m.stamp > 0 {
				item.When = time.UnixMilli(m.stamp)
				if m.stamp < 10_000_000_000 {
					item.When = time.Unix(m.stamp, 0)
				}
			}
			if !item.Deleted {
				item.MessageID = m.stableID()
				if uid, err := strconv.ParseUint(m.remoteID, 10, 32); err == nil {
					item.UID, item.Validity = uint32(uid), folders.validity[m.folder]
					item.OriginalFolder = folders.paths[m.folder]
				}
				item.Err = s.rebuild(ctx, m, &item, maxBytes)
			}
			visit(item)
		}
		if len(page) < 100 {
			return nil
		}
	}
}

func (s *store) rebuild(ctx context.Context, m metadata, item *Item, maxBytes int64) error {
	content, err := s.content(ctx, m.id, maxBytes)
	if err != nil && err != errMissingBody {
		return err
	}
	noBody := err == errMissingBody
	item.Incomplete, err = s.attachments(ctx, m, &content)
	if err != nil {
		return err
	}
	if noBody && len(content.Attachments) == 0 {
		item.MissingBody = true
		return nil
	}
	raw, err := mailproto.BuildArchivedMIME(m.header(item.When, item.MessageID), content)
	if err != nil || int64(len(raw)) > maxBytes {
		return apperr.New(apperr.CodeInvalidInput, "无法还原这封邮件，或邮件过大")
	}
	item.Raw = raw
	return nil
}
