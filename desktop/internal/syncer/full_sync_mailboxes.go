package syncer

import (
	"context"
	"database/sql"
	"strings"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/profilemgr"
)

func pickNextFullSyncMailbox(ctx context.Context, db *sql.DB, id string, junk bool) (backfillMailboxRow, bool, error) {
	allowed := fullSyncAllowedFolders(junk)
	rows, err := db.QueryContext(ctx, `
		SELECT id, account_id, remote_name, local_folder, uid_validity, oldest_uid, last_uid, total_count, remote_id
		FROM remote_mailboxes WHERE account_id=? AND history_exhausted=0 ORDER BY id`, id)
	if err != nil {
		return backfillMailboxRow{}, false, err
	}
	defer rows.Close()
	var best backfillMailboxRow
	for rows.Next() {
		var mb backfillMailboxRow
		if err := rows.Scan(&mb.ID, &mb.AccountID, &mb.RemoteName, &mb.LocalFolder, &mb.UIDValidity,
			&mb.OldestUID, &mb.LastUID, &mb.TotalCount, &mb.RemoteID); err != nil {
			return backfillMailboxRow{}, false, err
		}
		if !allowed[strings.ToLower(strings.TrimSpace(mb.LocalFolder))] {
			continue
		}
		p, bestPriority := folderPriority(mb.LocalFolder), folderPriority(best.LocalFolder)
		if best.ID == "" || p < bestPriority || (p == bestPriority && mb.TotalCount > best.TotalCount) {
			best = mb
		}
	}
	if err := rows.Err(); err != nil {
		return backfillMailboxRow{}, false, err
	}
	return best, best.ID != "", nil
}

func (m *Manager) runFullSyncStep(ctx context.Context, sess *profilemgr.Session, mb backfillMailboxRow,
	cli **imapclient.Client, download *imapDownload, report func(backfillStep)) error {
	unlock, err := m.lockBackfill(ctx, mb.ID)
	if err != nil {
		return err
	}
	defer unlock()
	mb, err = loadBackfillMailbox(ctx, sess.DB, mb.ID)
	if err != nil {
		return err
	}
	if mb.Exhausted {
		report(backfillStep{advanced: true}) // 等锁期间另一个回填调用已经完成此邮箱。
		return nil
	}
	m.mu.Lock()
	hook, tm, hooks := m.fullSyncBatchHook, m.tm, m.hooks
	m.mu.Unlock()
	if hook != nil {
		return hook(ctx, sess, mb, fullSyncBatchLimit, report)
	}
	if mb.RemoteID != "" {
		return backfillJMAPFolder(ctx, sess, hooks, mb, fullSyncBatchLimit, report)
	}
	cfg, acc, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, mb.AccountID)
	if err != nil {
		return err
	}
	reconnect := backfillIMAPDialer(ctx, cfg)
	if *cli == nil {
		*cli, err = dialIMAPIfActive(ctx, reconnect)
		if err != nil {
			return err
		}
	}
	*cli, err = backfillMailboxIMAPWithClient(ctx, *cli, reconnect, sess, hooks, acc, mb, fullSyncBatchLimit, download, report)
	return err
}
