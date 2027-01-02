package syncer

import (
	"database/sql"
	"strings"

	"omnimail/internal/mailproto"
)

func pendingOrRewrittenMessage(db *sql.DB, in IngestInput, remoteID string) (string, error) {
	id, err := pendingIMAPMessage(db, in, remoteID)
	if err != nil || id != "" {
		return id, err
	}
	return rewrittenSentMirror(db, in, remoteID)
}

// QQ 等服务会重写 Message-ID。仅在已发送目录中，用原编号核对同一账号的成功投递记录。
func rewrittenSentMirror(db *sql.DB, in IngestInput, remoteID string) (string, error) {
	if in.Folder != "sent" || remoteID == "" || in.Parsed == nil || in.Parsed.Sender.Email == "" {
		return "", nil
	}
	headers := mailproto.ExtractRawHeaderValues(in.Parsed.RawHeaders, "X-OQ-MSGID")
	if len(headers) != 1 {
		return "", nil
	}
	original := strings.Trim(strings.TrimSpace(headers[0]), "<>")
	if original == "" || original == remoteID {
		return "", nil
	}
	var id string
	err := db.QueryRow(`SELECT coalesce(min(m.id),'') FROM outbox_jobs j JOIN messages m ON m.id=j.message_id
 WHERE j.account_id=?1 AND j.state='sent' AND j.rfc_message_id=?2 AND m.account_id=?1 AND m.rfc_message_id=?2
 AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.folder='sent' AND m.sender_email=?3 COLLATE NOCASE
 AND m.subject=?4 AND NOT EXISTS(SELECT 1 FROM messages WHERE account_id=?1 AND rfc_message_id=?5 AND folder='sent')
 HAVING count(*)=1`, in.AccountID, original, in.Parsed.Sender.Email, in.Parsed.Subject, remoteID).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return id, err
}
