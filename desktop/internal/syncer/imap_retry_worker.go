package syncer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/search"
)

// 独立于实时收信；每次仅处理一封，取消工作空间时同步结束。
func (w *SyncWorker) bodyRetryLoop() {
	defer w.wg.Done()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.retryPendingBody(w.ctx)
		}
	}
}

func (w *SyncWorker) retryPendingBody(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, maxSyncCycleDuration)
	defer cancel()
	var mailbox string
	var uid imap.UID
	var validity uint32
	var failures int
	err := w.sess.DB.QueryRowContext(ctx, `SELECT r.mailbox_id,r.uid_validity,r.remote_uid,r.failures
        FROM imap_body_retries r JOIN remote_mailboxes b ON b.id=r.mailbox_id AND b.uid_validity=r.uid_validity
        WHERE b.account_id=? AND r.retry_at>0 AND r.retry_at<=? ORDER BY r.retry_at,r.remote_uid LIMIT 1`,
		w.accountID, time.Now().UnixMilli()).Scan(&mailbox, &validity, &uid, &failures)
	if errors.Is(err, sql.ErrNoRows) || ctx.Err() != nil {
		return
	}
	if err != nil {
		AppendSyncLog(w.sess.DB, w.sess.ProfileDir, w.accountID, "IMAP", "error", "body-retry", 0, "读取补拉队列失败", err.Error())
		return
	}
	start := time.Now()
	mb, err := loadBackfillMailbox(ctx, w.sess.DB, mailbox)
	if err == nil && mb.UIDValidity == validity && mb.AccountID == w.accountID {
		err = w.fetchPendingBody(ctx, mb, uid)
	}
	if ctx.Err() != nil {
		return
	}
	args := []any{mailbox, validity, uid}
	const where = " WHERE mailbox_id=? AND uid_validity=? AND remote_uid=?"
	var saveErr error
	if err == nil {
		_, saveErr = w.sess.DB.ExecContext(ctx, "DELETE FROM imap_body_retries"+where, args...)
	} else {
		delay := firstBodyRetry << min(max(failures-maxIMAPBodyFailureCycles+1, 1), 6)
		_, saveErr = w.sess.DB.ExecContext(ctx, "UPDATE imap_body_retries SET failures=failures+1,retry_at=?"+where,
			append([]any{time.Now().Add(delay).UnixMilli()}, args...)...)
	}
	level, msg, detail := "info", "补拉处理完成", ""
	if err = errors.Join(err, saveErr); err != nil {
		level, msg, detail = "warn", "补拉未完成，将稍后重试", friendlySyncReason(err)
	} else {
		emitBodyQueueProgress(w.bus, w.sess.DB, w.accountID)
	}
	AppendSyncLog(w.sess.DB, w.sess.ProfileDir, w.accountID, "IMAP", level, "body-retry", time.Since(start).Milliseconds(),
		fmt.Sprintf("UID=%d %s", uid, msg), detail)
}

func emitBodyQueueProgress(bus *events.Bus, db *sql.DB, account string) {
	if bus == nil {
		return
	}
	st := loadAccountFullSyncState(db, account)
	if st.State != FullSyncRunning {
		bus.Emit(events.SyncFullProgress, st.toEventPayload())
	}
}

func (w *SyncWorker) fetchPendingBody(ctx context.Context, mb backfillMailboxRow, uid imap.UID) error {
	cfg, acc, err := accounts.ResolveEndpointConfig(ctx, w.sess.DB, w.sess.Vault, w.tm, w.accountID)
	if err != nil {
		return err
	}
	opts := syncMailboxOptions{Ctx: ctx, ProfileDir: w.sess.ProfileDir, ExpectedUIDValidity: &mb.UIDValidity, Reconnect: backfillIMAPDialer(ctx, cfg)}
	cli, _, err := opts.reconnectMailbox(nil, mb.RemoteName)
	if err != nil {
		return err
	}
	defer func() { closeIMAPQuietly(cli, true) }()
	ids := []imap.UID{uid}
	present, err := verifyIMAPUIDs(cli, opts, ids)
	if err != nil || !present.Contains(uid) {
		return err
	}
	folder := mailproto.DiscoveredMailbox{RemoteName: mb.RemoteName, LocalFolder: mb.LocalFolder}
	_, cli, err = planMemoryBoundedBatches(cli, folder, &opts, ids)
	if err != nil {
		return err
	}
	opts.download = newIMAPDownload(w.bus, acc.ID, "retry")
	defer opts.download.close()
	msgs, cli, err := fetchMailboxBodies(cli, w.sess.DB, acc, folder, ids, opts)
	if err != nil {
		return err
	}
	step, oldest, err := storeHistoryBodies(w.sess, w.hooks, acc, mb, opts, ids, msgs, nil, nil, nil)
	if err != nil {
		return err
	}
	if oldest != uint32(uid) {
		return errors.New("补拉未能确认邮件")
	}
	if len(step.folders) > 0 && w.bus != nil {
		counts, _ := search.GetFolderCounts(w.sess.DB, "")
		w.bus.Emit(events.MailDelta, events.MailDeltaPayload{AccountID: acc.ID, HistoryFolders: step.folders, FolderCounts: counts.Counts})
	}
	return nil
}
