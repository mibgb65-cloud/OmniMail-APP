package mailmaster

import (
	"context"
	"strings"
)

// 不同版本保存的可选字段不同。拼接的列名只来自下方的固定列表。
func (s *store) prepareQueries(ctx context.Context) error {
	meta, err := s.columns(ctx, "MailMeta")
	if err != nil {
		return err
	}
	s.metaQuery = `SELECT LocalId,coalesce(nullif(OrigDate,0),ReceivedDate,0),coalesce(Subject,''),
 coalesce(nullif(Froms,''), Sender,''),coalesce(Tos,''),coalesce(Ccs,''),coalesce(MessageId,''),
 coalesce(Mailbox,''),coalesce(Unread,0)<>0,coalesce(Starred,0)<>0,coalesce(Deleted,0)<>0,coalesce(HasAttachments,0)<>0,` +
		meta.optional("Bccs", "ReplyTos", "ReferenceIds", "InReplyTos", "RemoteId") +
		" FROM MailMeta WHERE LocalId>? ORDER BY LocalId LIMIT 100"

	parts, err := s.columns(ctx, "MailAttachment")
	if err != nil || len(parts) == 0 {
		return err
	}
	transferred := "NULL"
	if parts["transferredsize"] {
		transferred = parts.integer("TransferredSize")
	}
	s.partQuery = `SELECT LocalId,coalesce(LocalPath,''),coalesce(nullif(Name,''),DispositionFileName,''),
 coalesce(ContentType,''),coalesce(Size,0),` + parts.optional("TransferEncoding", "ContentId") +
		", " + transferred + ", " + parts.integer("AttachmentType") +
		" FROM MailAttachment WHERE "
	return nil
}

type columns map[string]bool

func (s *store) columns(ctx context.Context, table string) (columns, error) {
	rows, err := s.mail.QueryContext(ctx, `SELECT name FROM pragma_table_info(?) WHERE EXISTS
 (SELECT 1 FROM pragma_table_list WHERE schema='main' AND name=? COLLATE NOCASE AND type='table')`, table, table)
	if err != nil {
		return nil, errStore
	}
	defer rows.Close()
	found := columns{}
	for rows.Next() {
		var name string
		if rows.Scan(&name) != nil {
			return nil, errStore
		}
		found[strings.ToLower(name)] = true
	}
	if rows.Err() != nil {
		return nil, errStore
	}
	return found, nil
}

func (c columns) optional(fields ...string) string {
	for i, field := range fields {
		fields[i] = "''"
		if c[strings.ToLower(field)] {
			fields[i] = "coalesce(" + field + ", '')"
		}
	}
	return strings.Join(fields, ", ")
}

func (c columns) integer(field string) string {
	if c[strings.ToLower(field)] {
		return "coalesce(" + field + ", 0)"
	}
	return "0"
}
