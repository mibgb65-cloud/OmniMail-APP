package syncer

import (
	"context"
	"sort"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/events"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

func (w *SyncWorker) dialCycleIMAP(
	cycleCtx context.Context,
	baseCtx context.Context,
	epCfg mailproto.EndpointConfig,
	reconnect imapReconnectFunc,
	start time.Time,
) (*imapclient.Client, error) {
	delays := w.connectBackoffs
	if delays == nil {
		delays = transientConnectBackoffs
	}
	jitterMax := 400 * time.Millisecond
	if w.connectJitterMax != nil {
		jitterMax = *w.connectJitterMax
	}
	workConn, _, err := connectWithTransientRetry(cycleCtx, reconnect, delays, jitterMax)
	if err != nil {
		if baseCtx.Err() != nil {
			return nil, baseCtx.Err()
		}
		st := classifyConnectStatus(err)
		w.reportStatus(st, formatStageLastError(connectEndpointStageLabel(epCfg), err), 0)
		w.emitSyncProgress("failed", "未能连接收件服务器")
		AppendSyncLog(w.sess.DB, w.sess.ProfileDir, w.accountID, "IMAP", "error", "auth", time.Since(start).Milliseconds(), "连接收件服务器失败", err.Error())
		return nil, err
	}
	return workConn, nil
}

func (w *SyncWorker) Trigger() {
	w.TriggerWithSource("manual")
}

func (w *SyncWorker) TriggerWithSource(source string) {
	w.state.requestTrigger(triggerModeFull, source)
	w.signalWake()
}

func (w *SyncWorker) TriggerInboxOnly(source string) {
	w.state.requestTrigger(triggerModeInboxOnly, source)
	w.signalWake()
}

func (w *SyncWorker) signalWake() {
	select {
	case w.wakeCh <- struct{}{}:
	default:
	}
}

func (w *SyncWorker) Snapshot() WorkerSnapshot {
	return w.state.snapshot(w.accountID)
}

func (w *SyncWorker) acquireSyncSlot(ctx context.Context) (func(), bool) {
	if w.sem == nil {
		return func() {}, true
	}
	select {
	case w.sem <- struct{}{}:
		return func() { <-w.sem }, true
	case <-ctx.Done():
		return func() {}, false
	}
}

func (w *SyncWorker) buildIMAPReconnect(ctx context.Context, epCfg mailproto.EndpointConfig) imapReconnectFunc {
	if w.dialIMAP != nil {
		return func() (*imapclient.Client, error) {
			return w.dialIMAP(ctx, epCfg, nil)
		}
	}
	return func() (*imapclient.Client, error) {
		cli, route, err := mailproto.ConnectIMAPWithRoute(ctx, epCfg, nil)
		if route != "" {
			w.state.setRoute(route)
		}
		return cli, err
	}
}

func (w *SyncWorker) resolveCycleMailboxes(
	ctx context.Context,
	workConn *imapclient.Client,
	mode triggerMode,
) ([]mailproto.DiscoveredMailbox, error) {
	// IMAP IDLE 实时唤醒且收件箱已初始化过时，直接只同步 INBOX，跳过全目录 LIST 与归档/垃圾箱串行遍历。
	if mode == triggerModeInboxOnly && w.hasSeededInbox() {
		w.emitSyncProgressWithMailbox("syncing", "正在同步收件箱邮件…", "INBOX")
		return []mailproto.DiscoveredMailbox{{RemoteName: "INBOX", LocalFolder: "inbox"}}, nil
	}
	w.emitSyncProgress("syncing", "正在读取邮件文件夹…")
	started := time.Now()
	boxes, err := listIMAPFolders(ctx, workConn)
	if err != nil {
		return nil, err
	}
	updated, err := mailfolders.ReconcileWithUpdates(ctx, w.sess.DB, w.accountID, boxes, started)
	if err != nil {
		return nil, err
	}
	emitSyncMailDelta(w.bus, w.sess.DB, events.MailDeltaPayload{AccountID: w.accountID, UpdatedIDs: updated})
	w.pruneIMAPBodyFailures(boxes)
	sort.SliceStable(boxes, func(i, j int) bool {
		return folderPriority(boxes[i].LocalFolder) < folderPriority(boxes[j].LocalFolder)
	})
	if mode == triggerModeInboxOnly {
		for _, b := range boxes {
			if !b.NoSelect && b.LocalFolder == "inbox" {
				return []mailproto.DiscoveredMailbox{b}, nil
			}
		}
	}
	return boxes, nil
}

func (w *SyncWorker) hasSeededInbox() bool {
	if w.sess == nil || w.sess.DB == nil {
		return false
	}
	var lastUID uint32
	err := w.sess.DB.QueryRow(
		`SELECT last_uid FROM remote_mailboxes WHERE account_id=? AND local_folder='inbox' AND last_uid > 0 LIMIT 1`,
		w.accountID,
	).Scan(&lastUID)
	return err == nil && lastUID > 0
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
