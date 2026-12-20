package services

import (
	"database/sql"
	"encoding/json"
	"regexp"
	"strings"

	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

type inviteCandidate struct {
	row     int64
	id, sha string
}

var calendarPartMarker = regexp.MustCompile(`(?i)text/calendar|\.ics\b|begin:vcalendar`)

// RepairCalendarInvites 按新到旧处理升级前的本地缓存。未能读取的原件留到下次打开空间重试。
func RepairCalendarInvites(sess *profilemgr.Session, bus *events.Bus) {
	var cursor int64
	for sess.Ctx.Err() == nil {
		rows, err := sess.DB.QueryContext(sess.Ctx, `SELECT p.rowid, p.message_id,m.raw_blob_sha256
			FROM pending_invite_repairs p JOIN messages m ON m.id=p.message_id
			WHERE p.rowid>? AND m.size_bytes<=? ORDER BY p.rowid LIMIT 32`, cursor, 4<<20)
		if err != nil {
			return
		}
		var batch []inviteCandidate
		for rows.Next() {
			var item inviteCandidate
			if err := rows.Scan(&item.row, &item.id, &item.sha); err != nil {
				rows.Close()
				return
			}
			batch = append(batch, item)
		}
		rows.Close()
		if rows.Err() != nil || len(batch) == 0 {
			return
		}
		cursor = batch[len(batch)-1].row
		if err := repairInvites(sess, bus, batch); err != nil {
			return
		}
	}
}

func repairOpenedInvite(sess *profilemgr.Session, bus *events.Bus, target string) {
	target = strings.TrimSpace(target)
	var item inviteCandidate
	err := sess.DB.QueryRowContext(sess.Ctx, `SELECT p.message_id,m.raw_blob_sha256 FROM messages m
		JOIN pending_invite_repairs p ON p.message_id=m.id WHERE m.id=? OR m.thread_id=?
		ORDER BY m.id=? DESC, m.received_at DESC LIMIT 1`, target, target, target).Scan(&item.id, &item.sha)
	if err == nil {
		_ = repairInvites(sess, bus, []inviteCandidate{item})
	}
}

func repairInvites(sess *profilemgr.Session, bus *events.Bus, batch []inviteCandidate) error {
	if sess.Blobs == nil {
		return nil
	}
	var checked []inviteCandidate
	var updated []string
	for _, item := range batch {
		if err := sess.Ctx.Err(); err != nil {
			return err
		}
		raw, err := sess.Blobs.GetRawEML(item.sha)
		if err != nil {
			continue
		}
		if calendarPartMarker.Match(raw) {
			mail, err := mailproto.ParseRawMessage(raw)
			if err == nil && mail.RawICS != "" {
				ids, err := restoreInvite(sess, item, mail)
				if err != nil {
					return err
				}
				updated = append(updated, ids...)
			}
		}
		checked = append(checked, item)
	}
	if len(updated) > 0 && bus != nil && sess.Ctx.Err() == nil {
		bus.Emit(events.MailDelta, events.MailDeltaPayload{UpdatedIDs: updated})
		bus.Emit(events.CalendarChanged, events.CalendarChangedPayload{ProfileID: sess.Meta.ID})
	}
	if len(checked) == 0 {
		return nil
	}
	tx, err := sess.DB.BeginTx(sess.Ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range checked {
		if _, err := tx.Exec(`DELETE FROM pending_invite_repairs WHERE message_id=? AND EXISTS
			(SELECT 1 FROM messages WHERE id=? AND raw_blob_sha256=?)`, item.id, item.id, item.sha); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func restoreInvite(sess *profilemgr.Session, item inviteCandidate, mail *mailproto.ParsedEmail) ([]string, error) {
	tx, err := sess.DB.BeginTx(sess.Ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var account, email, sender, stored string
	err = tx.QueryRow(`SELECT m.account_id,a.email,m.sender_email,m.meeting_invite_json FROM messages m
		JOIN accounts a ON a.id=m.account_id JOIN pending_invite_repairs p ON p.message_id=m.id
		WHERE m.id=? AND m.raw_blob_sha256=? AND m.folder NOT IN ('spam','trash','drafts')`, item.id, item.sha).Scan(&account, &email, &sender, &stored)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	inv, err := mailproto.ParseICSInvite(mail.RawICS, mail.ICSFilename, email, mail.BodyText)
	if err != nil || inv == nil || inv.Method == "REPLY" || !strings.EqualFold(mail.Sender.Email, sender) {
		return nil, nil
	}
	ids := []string{item.id}
	if stored != "" {
		// 已回复、改期和取消的邀请仅补缺少的规则，不重放历史邀请或回执。
		var old mailproto.ParsedMeetingInvite
		if inv.Schedule == nil || json.Unmarshal([]byte(stored), &old) != nil || old.Schedule != nil || old.UID != inv.UID || old.Method != inv.Method || old.Sequence != inv.Sequence {
			return nil, nil
		}
		old.Schedule = inv.Schedule
		inv = &old
		_, err = tx.Exec(`UPDATE calendar_events SET schedule_json=? WHERE message_id=? AND account_id=? AND uid=?
			AND sequence=? AND schedule_json='' AND method!='CANCEL'`, inv.Schedule.JSON(), item.id, account, inv.UID, inv.Sequence)
		if err != nil {
			return nil, err
		}
	}
	mailproto.CheckCalendarConflict(tx, account, inv)
	data, err := json.Marshal(inv)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(`UPDATE messages SET meeting_invite_json=? WHERE id=?`, string(data), item.id); err != nil {
		return nil, err
	}
	if stored == "" {
		changed, err := applyIngestedCalendar(tx, account, email, item.id, sender, *inv)
		if err != nil {
			return nil, err
		}
		if changed != "" && changed != item.id {
			ids = append(ids, changed)
		}
	}
	return ids, tx.Commit()
}
