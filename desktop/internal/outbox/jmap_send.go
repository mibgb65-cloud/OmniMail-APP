package outbox

import (
	"context"
	"database/sql"

	"omnimail/internal/accounts"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func deliverJMAP(ctx context.Context, sess *profilemgr.Session, acc accounts.EmailAccountDTO, env EnvelopeMeta, raw []byte) (string, error) {
	client, err := accounts.OpenJMAP(ctx, sess.DB, sess.Vault, acc)
	if err != nil {
		return "", err
	}
	defer client.Close()
	mailboxes, err := client.DiscoverMailboxes(ctx)
	if err != nil {
		return "", err
	}
	sent := submissionMailbox(mailboxes.List, "sent")
	drafts := submissionMailbox(mailboxes.List, "drafts")
	var identity string
	_ = sess.DB.QueryRowContext(ctx, `SELECT jmap_identity_id FROM accounts WHERE id=?`, acc.ID).Scan(&identity)
	result, err := client.SendRawEML(ctx, raw, env.FromEmail, env.EnvelopeRecipients, sent, drafts, identity)
	if err == nil && result.IdentityID != "" && result.IdentityID != identity {
		_, _ = sess.DB.ExecContext(ctx, `UPDATE accounts SET jmap_identity_id=? WHERE id=?`, result.IdentityID, acc.ID)
	}
	return result.EmailID, err
}

func mergeJMAPSentMirror(db *sql.DB, job dueJobRow, remoteID string) {
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	var indexedID string
	// SSE 可能比发件队列先看到服务端已发送副本。保留带远端附件的版本，并回填本地 MIME。
	err = tx.QueryRow(`SELECT id FROM messages WHERE account_id=? AND remote_msg_id=?`, job.accountID, remoteID).Scan(&indexedID)
	if err == sql.ErrNoRows || indexedID == job.msgID {
		return // 后续同步会按 RFC Message-ID 绑定镜像，不能先占用远端 ID 以免丢失元数据。
	}
	if err != nil {
		return
	}
	var threadID string
	if err := tx.QueryRow(`SELECT thread_id FROM messages WHERE id=?`, job.msgID).Scan(&threadID); err != nil {
		return
	}
	if _, err := tx.Exec(`UPDATE messages SET raw_blob_sha256=?,bcc_json=(SELECT bcc_json FROM messages WHERE id=?) WHERE id=?`,
		job.rawSHA, job.msgID, indexedID); err != nil {
		return
	}
	if _, err := tx.Exec(`UPDATE outbox_jobs SET message_id=? WHERE id=?`, indexedID, job.id); err != nil {
		return
	}
	if _, err := tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, job.msgID); err != nil {
		return
	}
	if _, err := tx.Exec(`DELETE FROM messages WHERE id=?`, job.msgID); err != nil {
		return
	}
	if err := mailproto.RefreshThreadStats(tx, threadID); err == nil {
		_ = tx.Commit()
	}
}
func submissionMailbox(boxes []jmap.Mailbox, role string) string {
	for _, b := range boxes {
		if b.Role == role {
			return b.ID
		}
	}
	for _, b := range boxes {
		if mailproto.FolderForJMAPRole(b.Role, b.Name) == role {
			return b.ID
		}
	}
	return ""
}
