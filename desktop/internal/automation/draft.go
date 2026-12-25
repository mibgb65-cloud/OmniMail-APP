package automation

import (
	"database/sql"
	"encoding/json"
	"net/mail"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
)

func draftValues(db conditions.Queryer, id string, w *Workflow) (conditions.Values, int64, error) {
	var p mailproto.ParsedEmail
	var account, mode, to, cc, bcc, attachments string
	var stamp int64
	err := db.QueryRow(`SELECT d.account_id,d.mode,a.email,d.to_json,d.cc_json,d.bcc_json,d.subject,d.body_text,d.attachments_json,d.calendar_invite_json,d.updated_at
 FROM drafts d JOIN accounts a ON a.id=d.account_id WHERE d.id=?`, id).Scan(&account, &mode, &p.Sender.Email, &to, &cc, &bcc, &p.Subject, &p.BodyText, &attachments, &p.RawICS, &stamp)
	if err != nil {
		return nil, 0, err
	}
	if p.RawICS != "" {
		var invite struct{ Enabled bool }
		if err = json.Unmarshal([]byte(p.RawICS), &invite); err != nil {
			return nil, 0, err
		}
		if !invite.Enabled {
			p.RawICS = ""
		}
	}
	p.To = draftAddresses(to)
	p.Cc = draftAddresses(cc)
	p.Bcc = draftAddresses(bcc)
	var files []struct {
		Name      string
		SizeBytes int64
	}
	if err = json.Unmarshal([]byte(attachments), &files); err != nil {
		return nil, 0, err
	}
	for _, file := range files {
		p.Attachments = append(p.Attachments, mailproto.ParsedAttachment{Filename: file.Name, Ext: filepath.Ext(file.Name), RemoteSize: file.SizeBytes})
	}
	v, err := conditions.Mail(db, account, &p, w.nodes(), time.UnixMilli(stamp))
	if err != nil {
		return nil, 0, err
	}
	v.Set("draft_mode", mode)
	v.Flag("reply", oneOf(mode, "reply", "reply-all"))
	v.Flag("forward", mode == "forward")
	v.Set("direction", "out")
	return v, stamp, nil
}

func draftAddresses(raw string) []mailproto.EmailAddress {
	var list []string
	_ = json.Unmarshal([]byte(raw), &list)
	addresses := make([]mailproto.EmailAddress, 0, len(list))
	for _, s := range list {
		if addr, err := mail.ParseAddress(s); err == nil {
			s = addr.Address
		}
		addresses = append(addresses, mailproto.EmailAddress{Email: strings.TrimSpace(s)})
	}
	return addresses
}

func draftEvent(tx *sql.Tx, t Task, e Event) error {
	var background bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM automation_drafts WHERE draft_id=?)`, e.Object).Scan(&background)
	if err != nil || background {
		return err
	}
	w := t.Workflow
	v, stamp, err := draftValues(tx, e.Object, w)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if !w.match(v) {
		return nil
	}
	due := e.At
	key := "draft:" + e.Object
	if w.Event == "draft_idle" {
		due = w.after(stamp)
		e.Previous = number(stamp)
		key += "/" + e.Previous
	}
	return enqueue(tx, t, e, []Reference{{"draft", e.Object, v.First("account")}}, key, due)
}
