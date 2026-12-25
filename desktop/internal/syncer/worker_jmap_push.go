package syncer

import (
	"errors"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/jmap"
)

func (w *SyncWorker) jmapPushLoop(acc accounts.EmailAccountDTO) {
	if !acc.ImapIdle {
		w.emitPushState("disabled", 0)
		return // 设置开关会重启 worker；Manager 的定时轮询不受影响。
	}
	failures := 0
	var lastPushAt int64
	for w.ctx.Err() == nil {
		w.emitPushState("reconnecting", lastPushAt)
		cli, err := accounts.OpenJMAP(w.ctx, w.sess.DB, w.sess.Vault, acc)
		if err == nil {
			err = cli.WatchEventSource(w.ctx, jmap.PushCallbacks{
				Connected: func() {
					lastPushAt = time.Now().UnixMilli()
					w.emitPushState("sse_connected", lastPushAt)
					w.Trigger()
				},
				Heartbeat: func() {
					failures = 0
				},
				StateChange: func(email, mailbox string) {
					failures = 0
					lastPushAt = time.Now().UnixMilli()
					w.emitPushState("sse_connected", lastPushAt)
					var oldEmail, oldMailbox string
					err := w.sess.DB.QueryRowContext(w.ctx, `SELECT jmap_email_state,jmap_mailbox_state FROM accounts WHERE id=?`,
						w.accountID).Scan(&oldEmail, &oldMailbox)
					if err == nil && ((email != "" && email != oldEmail) || (mailbox != "" && mailbox != oldMailbox)) {
						w.Trigger()
					}
				},
			})
			cli.Close()
		}
		if w.ctx.Err() != nil {
			return
		}
		if apperr.CodeOf(err) == apperr.CodeAuthExpired {
			w.reportStatus("auth-expired", friendlySyncReason(err), 0)
			w.emitPushState("disabled", lastPushAt)
			return
		}
		if errors.Is(err, jmap.ErrPushUnsupported) {
			w.emitPushState("polling_fallback", lastPushAt)
			if !w.sleepWithCtx(15 * time.Minute) {
				return
			}
			continue
		}
		delay := backoffSchedule[min(failures, len(backoffSchedule)-1)]
		failures = min(failures+1, len(backoffSchedule)-1)
		w.emitPushState("reconnecting", lastPushAt)
		if !w.sleepWithCtx(delay) {
			return
		}
	}
}

func (w *SyncWorker) emitPushState(state string, lastPushAt int64) {
	_, err := w.sess.DB.ExecContext(w.ctx, `UPDATE accounts SET jmap_push_state=? WHERE id=? AND jmap_push_state<>?`,
		state, w.accountID, state)
	if err == nil && w.bus != nil {
		// 只发推送字段，不覆盖并发同步的连接或同步状态。
		w.bus.Emit(events.AccountStatus, events.AccountStatusPayload{
			AccountID: w.accountID, PushState: state, LastPushAt: lastPushAt,
		})
	}
}
