package syncer

import (
	"context"
	"database/sql"
	"strings"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

// 查看源码或导出时，先补齐仅保留正文的邮件，避免把拼接文本当作完整原件。
func EnsureIMAPOriginal(sess *profilemgr.Session, tm *oauth.TokenManager, id string) error {
	var needed bool
	err := sess.DB.QueryRowContext(sess.Ctx, `SELECT EXISTS(SELECT 1 FROM messages m
        JOIN accounts a ON a.id=m.account_id JOIN attachments t ON t.message_id=m.id
        WHERE m.id=? AND a.protocol='imap' AND m.raw_blob_sha256='' AND t.remote_blob_id LIKE 'imap-part:%')`, id).Scan(&needed)
	if err != nil || !needed {
		return err
	}
	ctx, cancel := context.WithTimeout(sess.Ctx, maxSyncCycleDuration)
	defer cancel()
	_, _, err = downloadIMAPData(ctx, sess.DB, sess.Vault, sess.Blobs, tm, id, "", "")
	return err
}

func downloadIMAPData(ctx context.Context, db *sql.DB, vault *security.Vault, blobs *storage.BlobStore, tm *oauth.TokenManager,
	msgID, remotePart, filename string) ([]byte, *storedIMAPAttachment, error) {
	var account, mailbox, name string
	var validity uint32
	var uid imap.UID
	var size int64
	err := db.QueryRowContext(ctx, `SELECT m.account_id,b.id,b.remote_name,b.uid_validity,m.remote_uid,m.size_bytes
        FROM messages m JOIN remote_mailboxes b ON b.id=m.remote_mailbox_id AND b.account_id=m.account_id
        WHERE m.id=? AND m.remote_uid>0`, msgID).Scan(&account, &mailbox, &name, &validity, &uid, &size)
	if err != nil {
		return nil, nil, apperr.New(apperr.CodeNotFound, "找不到原邮件的远端位置，请刷新邮箱后重试")
	}
	cfg, _, err := accounts.ResolveEndpointConfig(ctx, db, vault, tm, account)
	if err != nil {
		return nil, nil, err
	}
	opts := syncMailboxOptions{Ctx: ctx, Reconnect: backfillIMAPDialer(ctx, cfg)}
	if validity != 0 {
		opts.ExpectedUIDValidity = &validity
	}
	cli, _, err := opts.reconnectMailbox(nil, name)
	if err != nil {
		return nil, nil, err
	}
	defer closeIMAPQuietly(cli, true)
	if strings.HasPrefix(remotePart, imapPartPrefix) {
		att, err := fetchIMAPAttachmentPart(ctx, cli, blobs, uid, size, remotePart, filename)
		if err == nil {
			att.mailbox, att.uid, att.uidValidity = mailbox, uint32(uid), validity
			return nil, att, nil
		}
		if !canFetchOriginalAfterPartError(err) || ctx.Err() != nil {
			return nil, att, err
		}
	}
	part := &imap.FetchItemBodySection{Peek: true}
	msgs, _, err := fetchSections(ctx, cli, []imap.UID{uid}, []*imap.FetchItemBodySection{part}, size, downloadTimeout(size), nil)
	if err != nil {
		return nil, nil, err
	}
	if len(msgs) != 1 || len(msgs[0].FindBodySection(part)) == 0 {
		return nil, nil, apperr.New(apperr.CodeConnFailed, "服务器未返回原邮件")
	}
	raw := msgs[0].FindBodySection(part)
	sha, err := blobs.PutRawEML(raw)
	if err != nil {
		return nil, nil, err
	}
	result, err := db.ExecContext(ctx, `UPDATE messages SET raw_blob_sha256=? WHERE id=? AND remote_mailbox_id=? AND remote_uid=?
        AND EXISTS(SELECT 1 FROM remote_mailboxes WHERE id=? AND uid_validity=?)`, sha, msgID, mailbox, uid, mailbox, validity)
	if err != nil {
		return nil, nil, err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return nil, nil, errBackfillMailboxChanged
	}
	return raw, nil, nil
}
