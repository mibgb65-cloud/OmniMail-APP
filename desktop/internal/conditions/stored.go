package conditions

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/mailproto"
)

type Message struct {
	ID, Account, Thread, Folder, RFC, Self string
	Received                               int64
	Parsed                                 mailproto.ParsedEmail
	Values                                 Values
}

type rowScanner interface{ Scan(...any) error }

func Load(db Queryer, id string, nodes []Condition) (Message, error) {
	row := db.QueryRow(messageQuery(nodes)+" WHERE m.id=?", id)
	return Read(db, row, nodes)
}

// 在同一条查询中读取候选邮件与匹配所需字段，避免每一封邮件都重新查询。
func Select(tx *sql.Tx, nodes []Condition, filter string, args ...any) (*sql.Rows, error) {
	return tx.Query(messageQuery(nodes)+" WHERE "+filter, args...)
}

func messageQuery(nodes []Condition) string {
	column := func(sql, fallback string, fields ...string) string {
		if Uses(nodes, fields...) {
			return sql
		}
		return fallback
	}
	body := "''"
	if Uses(nodes, "body", "language", "keyword", "kind", "automated") {
		body = "m.body_text"
	}
	recipients := Uses(nodes, "to", "cc", "bcc", "recipient", "recipient_group", "participant_count", "direct", "cc_only")
	addresses := "'[]','[]','[]'"
	if recipients {
		addresses = "m.to_json,m.cc_json,m.bcc_json"
	}
	return `SELECT m.id,m.account_id,m.thread_id,m.folder,m.rfc_message_id,m.received_at,(SELECT email FROM accounts WHERE id=m.account_id),
 m.sender_name,m.sender_email,` + addresses + `,m.subject,` + body + `,m.in_reply_to,` + column("m.raw_headers", "''", "kind", "language", "automated") + `,m.is_unread=0,m.is_starred,m.has_attachments,
 m.size_bytes,` + column("m.security_json", "''", "suspicious", "security") + "," +
		column("m.meeting_invite_json", "''", "invitation", "kind", "conflict", "organizer", "attendee", "rsvp") + "," +
		column("(SELECT is_automated FROM message_chat_digest WHERE message_id=m.id)", "NULL", "automated", "kind") + "," +
		column("EXISTS(SELECT 1 FROM reply_reminders WHERE message_id=m.id)", "0", "waiting") + "," +
		column("EXISTS(SELECT 1 FROM answered_messages WHERE message_id=m.id)", "0", "answered") + "," +
		column("EXISTS(SELECT 1 FROM automation_filed WHERE message_id=m.id)", "0", "smart_filed") + "," +
		column("(SELECT json_group_array(label_id) FROM message_labels WHERE message_id=m.id)", "'[]'", "label") + "," +
		column("(SELECT json_group_array(rule_id) FROM automation_rule_hits WHERE message_id=m.id)", "'[]'", "rule") + "," +
		column(`coalesce((SELECT files FROM automation_sent_files WHERE message_id=m.id),
 (SELECT json_group_array(json_object('Filename',filename,'Ext',ext,'RemoteSize',size_bytes)) FROM attachments WHERE message_id=m.id AND is_inline=0))`,
			"'[]'", "attachment_ext", "attachment_name", "attachment_size", "attachment_count", "keyword", "has_attachment") + " FROM messages m"
}

func Read(db Queryer, row rowScanner, nodes []Condition) (Message, error) {
	var m Message
	var to, cc, bcc, warning, invite, attachments, labels, hits string
	var read, star, has, waiting, answered, smart bool
	var automated sql.NullBool
	var size int64
	p := &m.Parsed
	err := row.Scan(&m.ID, &m.Account, &m.Thread, &m.Folder, &m.RFC, &m.Received, &m.Self, &p.Sender.Name, &p.Sender.Email, &to, &cc, &bcc, &p.Subject, &p.BodyText, &p.InReplyTo, &p.RawHeaders, &read, &star, &has, &size, &warning, &invite, &automated, &waiting, &answered, &smart, &labels, &hits, &attachments)
	if err != nil {
		return m, err
	}
	p.RawICS = invite
	_ = json.Unmarshal([]byte(to), &p.To)
	_ = json.Unmarshal([]byte(cc), &p.Cc)
	_ = json.Unmarshal([]byte(bcc), &p.Bcc)
	if err = json.Unmarshal([]byte(attachments), &p.Attachments); err != nil {
		return m, err
	}
	v, err := messageValues(db, m.Account, p, nodes, time.UnixMilli(m.Received), m.Self)
	if err != nil {
		return m, err
	}
	if automated.Valid {
		v.Classify(p, automated.Bool)
	}
	v.Set("folder", m.Folder)
	v.Number("date_ms", m.Received)
	v.Number("size", size)
	v.Flag("has_attachment", has || len(p.Attachments) > 0)
	v.Flag("unread", !read)
	v.Flag("starred", star)
	v.Flag("waiting", waiting)
	v.Flag("answered", answered)
	v.Flag("snoozed", m.Folder == "snoozed")
	v.Flag("smart_filed", smart)
	var security struct{ Level string }
	_ = json.Unmarshal([]byte(warning), &security)
	v.Set("security", security.Level)
	v.Flag("suspicious", warning != "")
	for key, raw := range map[string]string{"rule": hits, "label": labels} {
		var list []string
		if err = json.Unmarshal([]byte(raw), &list); err != nil {
			return m, err
		}
		v[key] = list
	}
	v.Set("direction", "in")
	if strings.EqualFold(m.Self, p.Sender.Email) || m.Folder == "sent" {
		v.Set("direction", "out")
	}
	if Uses(nodes, "keyword") {
		v.Set("keyword", strings.Join(append([]string{p.Subject, p.BodyText, p.Sender.Name, p.Sender.Email}, v["attachment_name"]...), " "))
	}
	if Uses(nodes, "thread_count") {
		var count int64
		if err = db.QueryRow(`SELECT count(*) FROM messages WHERE account_id=? AND thread_id=? AND folder NOT IN ('drafts','trash','spam')`, m.Account, m.Thread).Scan(&count); err != nil {
			return m, err
		}
		v.Number("thread_count", count)
	}
	m.Values = v
	return m, nil
}
