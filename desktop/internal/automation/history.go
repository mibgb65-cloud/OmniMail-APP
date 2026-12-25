package automation

import (
	"database/sql"
	"encoding/json"
	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
	"strings"
)

func messageFacts(tx *sql.Tx, m *conditions.Message, w *Workflow, now int64) error {
	v := m.Values
	v.Number("age_hours", max(0, now-m.Received)/3600000)
	if w.Event == "first_sender" || conditions.Uses(w.nodes(), "first_contact") {
		var seen bool
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages WHERE account_id=? AND sender_email=? COLLATE NOCASE
   AND (received_at,id)<(?,?) AND folder NOT IN ('trash','spam','drafts','outbox','scheduled'))`, m.Account, m.Parsed.Sender.Email, m.Received, m.ID).Scan(&seen); err != nil {
			return err
		}
		v.Flag("first_contact", !seen)
	}
	v.Flag("conflict", false)
	if m.Parsed.RawICS != "" {
		var inv mailproto.ParsedMeetingInvite
		if json.Unmarshal([]byte(m.Parsed.RawICS), &inv) == nil {
			v.Set("method", inv.Method)
			v.Flag("conflict", inv.ConflictStatus == "conflict")
			v.Set("organizer", inv.OrganizerEmail)
			v.Set("rsvp", inv.RSVP)
			v.Set("title", inv.Title)
			for _, a := range inv.Attendees {
				v["attendee"] = append(v["attendee"], a.Email)
			}
		}
	}
	return nil
}

func historyTest(tx *sql.Tx, w *Workflow, m conditions.Message) (bool, error) {
	var ok bool
	var previous int64
	switch w.Event {
	case "first_domain":
		peers := []string{m.Parsed.Sender.Email}
		if m.Values.First("direction") == "out" {
			peers = m.Values["recipient"]
		}
		for _, peer := range peers {
			_, domain, found := strings.Cut(peer, "@")
			if !found || domain == "" {
				continue
			}
			err := tx.QueryRow(`SELECT NOT EXISTS(SELECT 1 FROM message_participants p JOIN messages x ON x.id=p.message_id
   WHERE x.account_id=? AND (x.received_at,x.id)<(?,?) AND x.folder NOT IN ('drafts','spam','trash','outbox','scheduled')
   AND lower(substr(p.peer_email,instr(p.peer_email,'@')+1))=lower(?))`, m.Account, m.Received, m.ID, domain).Scan(&ok)
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	case "participant_added":
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages WHERE account_id=?1 AND thread_id=?2 AND id<>?3 AND received_at<=?4)
  AND EXISTS(SELECT 1 FROM message_participants p WHERE p.message_id=?3 AND p.peer_email<>?5 AND NOT EXISTS(
   SELECT 1 FROM messages x JOIN message_participants y ON y.message_id=x.id WHERE x.account_id=?1 AND x.thread_id=?2
    AND x.id<>?3 AND x.received_at<=?4 AND y.peer_email=p.peer_email))`, m.Account, m.Thread, m.ID, m.Received, m.Self).Scan(&ok)
		return ok, err
	case "contact_return":
		err := tx.QueryRow(`SELECT coalesce(max(x.received_at),0) FROM message_participants p JOIN messages x ON x.id=p.message_id
 WHERE p.peer_email=? AND x.account_id=? AND x.id<>? AND x.received_at<=? AND x.folder NOT IN ('trash','spam','drafts','outbox','scheduled')`, m.Parsed.Sender.Email, m.Account, m.ID, m.Received).Scan(&previous)
		if err != nil {
			return false, err
		}
	case "thread_return":
		err := tx.QueryRow(`SELECT coalesce(max(received_at),0) FROM messages WHERE account_id=? AND thread_id=? AND id<>? AND received_at<=? AND folder NOT IN ('trash','spam','drafts','outbox','scheduled')`, m.Account, m.Thread, m.ID, m.Received).Scan(&previous)
		if err != nil {
			return false, err
		}
	}
	return previous > 0 && w.after(previous) <= m.Received, nil
}

func similarFile(tx *sql.Tx, w *Workflow, m conditions.Message) (bool, error) {
	var found bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM attachments a JOIN attachments b ON a.message_id<>b.message_id
 JOIN messages x ON x.id=b.message_id WHERE a.message_id=? AND a.is_inline=0 AND b.is_inline=0
 AND x.account_id=? AND (x.received_at,x.id)<(?,a.message_id) AND x.folder NOT IN ('spam','trash','drafts')
 AND (a.filename=b.filename COLLATE NOCASE OR (?='type' AND a.ext<>'' AND a.ext=b.ext COLLATE NOCASE)))`, m.ID, m.Account, m.Received, w.Target).Scan(&found)
	return found, err
}

func isBounce(m conditions.Message) bool {
	addr := strings.ToLower(m.Parsed.Sender.Email)
	return strings.HasPrefix(addr, "mailer-daemon@") || strings.HasPrefix(addr, "postmaster@") || strings.Contains(strings.ToLower(m.Parsed.RawHeaders), "report-type=delivery-status")
}

func replyToUs(tx *sql.Tx, m conditions.Message) (bool, error) {
	if m.Values.First("automated") == "true" || isBounce(m) || m.Values.First("forward") == "true" {
		return false, nil
	}
	var found bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages s JOIN messages r ON r.id=?
 WHERE s.account_id=r.account_id AND s.rfc_message_id<>'' AND s.id<>r.id AND (s.folder='sent' OR EXISTS(SELECT 1 FROM outbox_jobs j WHERE j.message_id=s.id AND j.state='sent'))
 AND (trim(r.in_reply_to,'<>')=trim(s.rfc_message_id,'<>') OR EXISTS(SELECT 1 FROM json_each(r.references_json) WHERE trim(value,'<>')=trim(s.rfc_message_id,'<>'))))`, m.ID).Scan(&found)
	return found, err
}

// 只认同一邮箱中，能沿回复头关联到原发信的收件人回复。退信和自动应答不中止跟进。
func peerAnswered(tx *sql.Tx, m conditions.Message) (bool, error) {
	if m.RFC == "" {
		return false, nil
	}
	var found bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages r JOIN message_participants p ON p.message_id=?1 AND p.peer_email=r.sender_email AND p.role IN ('to','cc')
 LEFT JOIN message_chat_digest d ON d.message_id=r.id WHERE r.account_id=?2 AND r.id<>?1 AND r.received_at>=?3 AND r.folder NOT IN ('spam','trash','drafts','outbox','scheduled','sent')
 AND coalesce(d.is_automated,0)=0 AND lower(r.sender_email) NOT LIKE 'mailer-daemon@%' AND lower(r.sender_email) NOT LIKE 'postmaster@%'
 AND lower(r.raw_headers) NOT LIKE '%auto-submitted: auto-%' AND lower(r.raw_headers) NOT LIKE '%report-type=delivery-status%'
 AND (trim(r.in_reply_to,'<>')=?4 OR EXISTS(SELECT 1 FROM json_each(r.references_json) WHERE trim(value,'<>')=?4)))`, m.ID, m.Account, m.Received, strings.Trim(m.RFC, "<>")).Scan(&found)
	return found, err
}
