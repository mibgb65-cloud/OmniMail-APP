package outbox

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

func (s *Scheduler) notifyWake() {
	if s == nil || s.wakeCh == nil {
		return
	}
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func (s *Scheduler) spawnProcessDueJobs(sess *profilemgr.Session) {
	if s == nil || sess == nil {
		return
	}
	s.asyncWG.Add(1)
	go func() {
		defer s.asyncWG.Done()
		s.processDueJobs(sess.Ctx, sess)
	}()
}

func (s *Scheduler) runTickerLoop(ctx context.Context, sess *profilemgr.Session) {
	// 启动时立即补扫一次；无待发任务时进入零轮询休眠，仅在新入队或最近到期时间点唤醒。
	for {
		s.processDueJobs(ctx, sess)
		if ctx.Err() != nil {
			return
		}
		wait, hasPending := nextPendingWait(sess)
		if !hasPending {
			select {
			case <-ctx.Done():
				return
			case <-s.wakeCh:
				continue
			}
		}
		if wait <= 0 {
			continue
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.wakeCh:
			timer.Stop()
		case <-timer.C:
		}
	}
}

func nextPendingWait(sess *profilemgr.Session) (time.Duration, bool) {
	if sess == nil || sess.DB == nil {
		return 0, false
	}
	var nextAt sql.NullInt64
	err := sess.DB.QueryRow(`
		SELECT MIN(not_before_at) FROM outbox_jobs
		WHERE state IN ('undo_pending', 'scheduled', 'failed_retry')
	`).Scan(&nextAt)
	if err != nil || !nextAt.Valid {
		return 0, false
	}
	diffMs := nextAt.Int64 - time.Now().UnixMilli()
	if diffMs <= 0 {
		return 10 * time.Millisecond, true
	}
	return time.Duration(diffMs)*time.Millisecond + 15*time.Millisecond, true
}

func resolveJobID(db *sql.DB, id string) string {
	var jobID string
	if db.QueryRow(`SELECT id FROM outbox_jobs WHERE id=? OR message_id=? LIMIT 1`, id, id).Scan(&jobID) == nil && jobID != "" {
		return jobID
	}
	return id
}

func (s *Scheduler) emitOutboxAndDelta(db *sql.DB, accountID, jobID, state string, notBefore int64, lastErr string) {
	s.notifyWake()
	if s.bus == nil {
		return
	}
	s.bus.Emit(events.OutboxUpdated, events.OutboxUpdatedPayload{
		JobID: jobID, State: state, NotBeforeAt: notBefore, LastError: lastErr,
	})
	counts, _ := search.GetFolderCounts(db, "")
	s.bus.Emit(events.MailDelta, events.MailDeltaPayload{
		AccountID: accountID, FolderCounts: counts.Counts,
	})
}
