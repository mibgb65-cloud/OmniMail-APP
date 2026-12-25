package syncer

import (
	"context"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
)

var backoffSchedule = []time.Duration{
	5 * time.Second, 15 * time.Second, 30 * time.Second,
	60 * time.Second, 180 * time.Second, 300 * time.Second,
}

const maxSyncCycleDuration = 4 * time.Minute

type SyncWorker struct {
	accountID         string
	sess              *profilemgr.Session
	tm                *oauth.TokenManager
	bus               *events.Bus
	hooks             PipelineHooks
	sem               chan struct{}
	inboxSem          chan struct{}
	ctx               context.Context
	cancel            context.CancelFunc
	wakeCh            chan struct{}
	wg                sync.WaitGroup
	state             workerStateTracker
	dialIMAP          func(ctx context.Context, cfg mailproto.EndpointConfig, unilateral *imapclient.UnilateralDataHandler) (*imapclient.Client, error)
	connectBackoffs   []time.Duration
	connectJitterMax  *time.Duration
	imapBodyFailures  map[string]*imapBodyFailures // 仅普通同步循环读写。
	singleBodyTimeout time.Duration
}

func newSyncWorker(parent context.Context, sess *profilemgr.Session, accountID string, tm *oauth.TokenManager, bus *events.Bus, hooks PipelineHooks, sem, inboxSem chan struct{}) *SyncWorker {
	ctx, cancel := context.WithCancel(parent)
	w := &SyncWorker{
		accountID: accountID, sess: sess, tm: tm, bus: bus, hooks: hooks, sem: sem, inboxSem: inboxSem,
		ctx: ctx, cancel: cancel, wakeCh: make(chan struct{}, 1),
	}
	w.wg.Add(3)
	go w.syncLoop()
	go w.idleLoop()
	go w.bodyRetryLoop()
	return w
}

func (w *SyncWorker) Stop() {
	w.cancel()
	w.wg.Wait()
}

func (w *SyncWorker) syncLoop() {
	defer w.wg.Done()
	w.TriggerWithSource("startup")
	failures := 0
	for {
		select {
		case <-w.ctx.Done():
			return
		case <-w.wakeCh:
			err := w.runTriggeredSyncCycle()
			if err == nil {
				failures = 0
				continue
			}
			if apperr.CodeOf(err) == apperr.CodeAuthExpired {
				continue
			}
			delay := backoffSchedule[min(failures, len(backoffSchedule)-1)]
			jitter := time.Duration(rand.IntN(1500)) * time.Millisecond
			failures++
			timer := time.NewTimer(delay + jitter)
			select {
			case <-w.ctx.Done():
				timer.Stop()
				return
			case <-w.wakeCh:
				timer.Stop()
				failures = 0
				w.signalWake()
			case <-timer.C:
				w.TriggerWithSource("retry")
			}
		}
	}
}

func (w *SyncWorker) runOneSyncCycle() error {
	return w.runSyncCycleWithMode(triggerModeFull, "manual")
}

func (w *SyncWorker) runSyncCycleWithMode(mode triggerMode, source string) error {
	baseCtx := w.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	release, ok := w.acquireSyncSlot(baseCtx)
	if !ok {
		return baseCtx.Err()
	}
	defer release()
	return w.runSyncCycle(baseCtx, mode, source)
}

func (w *SyncWorker) runSyncCycle(baseCtx context.Context, mode triggerMode, source string) error {
	cycleCtx, cancelCycle := context.WithTimeout(baseCtx, maxSyncCycleDuration)
	defer cancelCycle()

	start := time.Now()
	w.state.beginCycle(w.accountID, source, start)
	defer w.state.endCycle(w.accountID)

	w.emitSyncProgress("syncing", "正在连接收件服务器…")
	epCfg, accDTO, err := accounts.ResolveEndpointConfig(cycleCtx, w.sess.DB, w.sess.Vault, w.tm, w.accountID)
	if accDTO.Protocol == "jmap" {
		return w.runJMAPSync(accDTO, start)
	}
	if err != nil {
		w.reportStatus(classifyConnectStatus(err), formatStageLastError("读取邮箱凭据失败", err), 0)
		w.emitSyncProgress("failed", "未能读取邮箱凭据")
		AppendSyncLog(w.sess.DB, w.sess.ProfileDir, w.accountID, "IMAP", "error", "auth", time.Since(start).Milliseconds(), "读取邮箱凭据失败", err.Error())
		return err
	}
	w.reportStatus("syncing", "", 0)

	reconnect := w.buildIMAPReconnect(cycleCtx, epCfg)
	workConn, err := w.dialCycleIMAP(cycleCtx, baseCtx, epCfg, reconnect, start)
	if err != nil {
		return err
	}
	defer func() { closeIMAPQuietly(workConn, false) }()

	w.state.updateStage("正在同步本地操作…", "")
	flushIMAPOps(cycleCtx, w.sess.DB, workConn, w.accountID, w.bus)

	boxes, err := w.resolveCycleMailboxes(cycleCtx, workConn, mode)
	if err != nil {
		if baseCtx.Err() != nil {
			return baseCtx.Err()
		}
		w.reportStatus("error", formatStageLastError("读取邮件文件夹列表失败", err), 0)
		w.emitSyncProgress("failed", "未能读取邮件文件夹")
		AppendSyncLog(w.sess.DB, w.sess.ProfileDir, w.accountID, "IMAP", "error", "list", time.Since(start).Milliseconds(), "读取邮件文件夹列表失败", err.Error())
		return err
	}

	changes := w.newIMAPCycleChanges(baseCtx)
	allAdded, syncedBox, failedBox, folderErrors, finalConn := w.syncBoxesWithReconnect(cycleCtx, workConn, accDTO, boxes, reconnect, changes)
	workConn = finalConn
	// IDLE 只同步收件箱，规则移动也应在这次连接上及时写回。
	if workConn != nil && len(allAdded) > 0 {
		flushIMAPOps(cycleCtx, w.sess.DB, workConn, w.accountID, w.bus)
	}
	if baseCtx.Err() != nil {
		return baseCtx.Err()
	}

	w.finishSyncProgress(syncedBox || len(allAdded) > 0, failedBox, summarizeFolderErrors(folderErrors))
	w.flushIMAPChanges(changes)
	if err := cycleCtx.Err(); err != nil {
		return err
	}
	if w.consumeIMAPBodyRetry() {
		return errIMAPNeedsBodyRetry
	}
	if !failedBox {
		AppendSyncLog(w.sess.DB, w.sess.ProfileDir, w.accountID, "IMAP", "info", "imap", time.Since(start).Milliseconds(), "邮箱增量同步完成", "")
	}
	return nil
}

func (w *SyncWorker) reportStatus(status, lastErr string, syncedMs int64) {
	cleanErr := strings.TrimSpace(security.RedactSensitive(lastErr))
	if status == "connected" {
		cleanErr = ""
	}
	accounts.UpdateStatus(w.sess.DB, w.accountID, status, cleanErr, syncedMs)
	if w.bus != nil {
		w.bus.Emit(events.AccountStatus, events.AccountStatusPayload{
			AccountID: w.accountID, Status: status, LastError: cleanErr, LastSyncedAt: syncedMs,
		})
	}
}
