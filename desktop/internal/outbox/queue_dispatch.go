package outbox

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"sync"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

const maxConcurrentDeliveries = 3

// 只有调度循环认领任务。忙碌账户留在队列中，其他账户仍可按时发件。
func (s *Scheduler) runQueue(ctx context.Context, sess *profilemgr.Session, waitFuture bool) {
	var active [maxConcurrentDeliveries]string
	done := make(chan int, len(active))
	running := 0
	appendSlots := make(chan struct{}, maxConcurrentDeliveries)
	var sentCopies sync.WaitGroup
	defer sentCopies.Wait()
	appendSent := func(ep mailproto.EndpointConfig, sha string, size int64) {
		select {
		case appendSlots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		sentCopies.Go(func() {
			defer func() { <-appendSlots }()
			r, err := sess.Blobs.OpenRawEML(sha)
			if err == nil {
				defer r.Close()
				appendToRemoteSent(ctx, sess.DB, ep, mimePayload{reader: r, size: size})
			}
		})
	}
	for ctx.Err() == nil {
		var timer *time.Timer
		if running < len(active) {
			job, due, err := nextEligibleJob(ctx, sess.DB, active)
			switch {
			case err == nil && due <= time.Now().UnixMilli():
				claimed, err := claimJob(ctx, sess.DB, job, due)
				if err != nil {
					timer = time.NewTimer(250 * time.Millisecond)
					break
				}
				if claimed {
					slot := slices.Index(active[:], "")
					active[slot] = job.accountID
					running++
					go func() {
						defer func() { done <- slot }()
						s.deliverSingleJob(ctx, sess, job, appendSent)
					}()
				}
				continue
			case !waitFuture && running == 0:
				return
			case err == nil && waitFuture:
				timer = time.NewTimer(time.Until(time.UnixMilli(due)))
			case err != nil && !errors.Is(err, sql.ErrNoRows) && waitFuture:
				timer = time.NewTimer(250 * time.Millisecond)
			}
		}
		var dueCh <-chan time.Time
		if timer != nil {
			dueCh = timer.C
		}
		select {
		case slot := <-done:
			active[slot] = ""
			running--
		case <-s.wakeCh:
		case <-dueCh:
		case <-ctx.Done():
		}
		if timer != nil {
			timer.Stop()
		}
	}
	// 空间关闭前要等投递完成状态写入，包括服务器确认结果不明的情况。
	for range running {
		<-done
	}
}

func nextEligibleJob(ctx context.Context, db *sql.DB, active [maxConcurrentDeliveries]string) (dueJobRow, int64, error) {
	var job dueJobRow
	var due int64
	err := db.QueryRowContext(ctx, `
		SELECT id, account_id, draft_id, message_id, rfc_message_id, envelope_json,
		       raw_mime_sha256, state, retry_count, max_retries, not_before_at,
		       COALESCE((SELECT size_bytes FROM messages WHERE id=outbox_jobs.message_id), 0)
		FROM outbox_jobs
		WHERE state IN ('undo_pending', 'scheduled', 'failed_retry') AND account_id NOT IN (?, ?, ?)
		ORDER BY not_before_at, created_at, rowid LIMIT 1
	`, active[0], active[1], active[2]).Scan(
		&job.id, &job.accountID, &job.draftID, &job.msgID, &job.rfcID, &job.envJSON,
		&job.rawSHA, &job.state, &job.retryCount, &job.maxRetries, &due, &job.rawSize,
	)
	return job, due, err
}

func claimJob(ctx context.Context, db *sql.DB, job dueJobRow, due int64) (bool, error) {
	// 读队列期间仍可撤销或改期。只有读到的状态与到期时间仍匹配才认领。
	res, err := db.ExecContext(ctx, `UPDATE outbox_jobs SET state='sending', updated_at=?
		WHERE id=? AND state=? AND not_before_at=?`, time.Now().UnixMilli(), job.id, job.state, due)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
