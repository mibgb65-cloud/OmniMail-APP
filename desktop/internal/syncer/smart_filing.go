package syncer

import (
	"database/sql"
	"omnimail/internal/mailfolders"
)

func smartFolder(tx *sql.Tx, in IngestInput, decision PreIngestDecision, received int64) string {
	if in.Source != IngestSourceIncremental || in.RemoteUID == 0 || in.RemoteMailboxID == "" || in.RemoteMsgID != "" || (in.Folder != "inbox" && in.Folder != "sent") {
		return ""
	}
	if decision.OverrideFolder != "" || len(decision.HitRuleIDs) > 0 || decision.SecurityJSON != "" {
		return ""
	}
	p := in.Parsed
	return mailfolders.Destination(tx, in.AccountID, in.Folder, p.Subject, p.BodyText, p.BodyHTML, received)
}

// 本机发信先落为无 UID 的已发送镜像。和服务器副本绑定的同一事务里再排队移动。
func fileSentMirror(tx *sql.Tx, in IngestInput, id string) error {
	if in.Folder != "sent" || in.Parsed == nil {
		return nil
	}
	var received int64
	err := tx.QueryRow(`SELECT m.received_at FROM messages m JOIN outbox_jobs j ON j.message_id=m.id
 WHERE m.id=? AND m.account_id=? AND m.folder='sent' AND j.state='sent'`, id, in.AccountID).Scan(&received)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	p := in.Parsed
	target := mailfolders.Destination(tx, in.AccountID, "sent", p.Subject, p.BodyText, p.BodyHTML, received)
	if target == "" {
		return nil
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO automation_filed(message_id) VALUES (?)`, id); err != nil {
		return err
	}
	_, err = MoveMessagesTx(tx, []string{id}, target)
	return err
}
