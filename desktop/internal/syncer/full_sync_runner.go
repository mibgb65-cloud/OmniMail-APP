package syncer

import (
	"context"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
)

const (
	fullSyncMinFreeBytes uint64 = 512 * 1024 * 1024
	fullSyncBatchLimit          = 60
	fullSyncBatchPause          = 350 * time.Millisecond
)

var fullSyncRetryDelays = []time.Duration{3 * time.Second, 10 * time.Second, 30 * time.Second}

func (m *Manager) SetDiskFreeProbe(fn func(dir string) uint64) {
	m.mu.Lock()
	m.diskFreeProbe = fn
	m.mu.Unlock()
}

func (m *Manager) checkFullSyncDiskSpace(dir string) bool {
	m.mu.Lock()
	probe := m.diskFreeProbe
	m.mu.Unlock()
	if probe == nil || dir == "" {
		return true
	}
	free := probe(dir)
	return free == 0 || free >= fullSyncMinFreeBytes
}

func (m *Manager) runFullSyncLoop(ctx context.Context, sess *profilemgr.Session, runner *fullSyncRunner,
	st FullSyncStateDTO, delays []time.Duration) {
	defer m.releaseFullSyncRunner(st.AccountID, runner)
	select {
	case m.fullSyncSem <- struct{}{}:
		defer func() { <-m.fullSyncSem }()
	case <-ctx.Done():
		return
	}
	var cli *imapclient.Client
	defer func() { closeIMAPQuietly(cli, ctx.Err() != nil) }()
	publish := historyPublisher{m: m, sess: sess, accountID: st.AccountID}
	defer publish.flush()
	download := newIMAPDownload(m.bus, st.AccountID, "full")
	defer download.close()
	failures := 0
	for ctx.Err() == nil {
		if !m.checkFullSyncDiskSpace(sess.ProfileDir) {
			m.finishFullSyncRun(sess, &st, FullSyncPaused, "本地磁盘剩余空间低于 512 MB，已自动暂停同步")
			return
		}
		mb, ok, err := pickNextFullSyncMailbox(ctx, sess.DB, st.AccountID, st.IncludeJunk)
		if err == nil && !ok {
			m.finishFullSyncRun(sess, &st, FullSyncCompleted, "")
			return
		}
		var step backfillStep
		var stateErr error
		if err == nil {
			if st.CurrentFolder != mb.LocalFolder {
				st.CurrentFolder = mb.LocalFolder
				stateErr = m.publishFullSyncState(sess, &st)
				if stateErr != nil {
					m.finishFullSyncRun(sess, &st, FullSyncError, "无法保存历史同步进度")
					return
				}
			}
			err = m.runFullSyncStep(ctx, sess, mb, &cli, download, func(part backfillStep) {
				step.merge(part)
				st.FetchedCount += part.created
				publish.record(part)
				if part.created > 0 || part.advanced {
					st.Phase, st.LastError = "", ""
					if stateErr == nil {
						stateErr = m.publishFullSyncState(sess, &st)
					}
				}
			})
		}
		if ctx.Err() != nil {
			return
		}
		if stateErr != nil {
			m.finishFullSyncRun(sess, &st, FullSyncError, "无法保存历史同步进度")
			return
		}
		if step.created > 0 || step.advanced {
			failures = 0
			if err != nil {
				closeIMAPQuietly(cli, true)
				cli = nil
			}
			if !sleepWithContext(ctx, fullSyncBatchPause) {
				return
			}
			continue
		}
		var reason string
		if err == nil {
			reason = "历史邮件同步未取得进展，请重试"
		} else {
			reason = apperr.MessageOf(err, friendlySyncReason(err))
			AppendSyncLog(sess.DB, sess.ProfileDir, st.AccountID, "", "error", "full-sync", 0, "历史邮件同步失败", err.Error())
		}
		closeIMAPQuietly(cli, true)
		cli = nil
		failures++
		// 三次无进展后不再发起请求；最后一次退避结束即退出。
		st.Phase, st.LastError = "retrying", reason
		if saveErr := m.publishFullSyncState(sess, &st); saveErr != nil {
			m.finishFullSyncRun(sess, &st, FullSyncError, "无法保存历史同步重试状态")
			return
		}
		if len(delays) != 0 && !sleepWithContext(ctx, delays[min(failures, len(delays))-1]) {
			return
		}
		// 测试可传入空退避表，让首次失败直接收敛。
		if failures >= max(1, len(delays)) {
			m.finishFullSyncRun(sess, &st, FullSyncError, reason)
			return
		}
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
