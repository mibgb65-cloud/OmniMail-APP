package chatview

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var runningDigests sync.Map
var digestRetryDelays = [...]time.Duration{2 * time.Second, 5 * time.Second, 15 * time.Second}

// StartDigestBackfill 启动受空间生命周期约束的单飞回填，前台读路径不写库。
func StartDigestBackfill(ctx context.Context, db *sql.DB) {
	if ctx == nil || db == nil {
		return
	}
	if _, running := runningDigests.LoadOrStore(db, struct{}{}); running {
		return
	}
	go func() {
		defer runningDigests.Delete(db)
		runDigestBackfill(ctx, func(before *digestKey) (*digestKey, bool, error) {
			_, next, skipped, err := backfillDigests(ctx, db, digestBatchLimit, before)
			return next, skipped, err
		}, digestRetryDelays[:], waitForDigestBatch)
	}()
}

func runDigestBackfill(ctx context.Context, batch func(*digestKey) (*digestKey, bool, error), backoffs []time.Duration,
	wait func(context.Context, time.Duration) bool) {
	// 给启动时的网络同步和 UI 查询让出首个时间片。
	delay := 300 * time.Millisecond
	var before *digestKey
	var skipped, rescanned bool
	retry := 0
	for wait(ctx, delay) {
		next, missed, err := batch(before)
		if err != nil {
			if ctx.Err() != nil || !isDigestLockBusy(err) || retry == len(backoffs) {
				return
			}
			delay = backoffs[retry]
			retry++
			continue // 提交失败重试同一游标，避免漏掉该批。
		}
		if next == nil {
			// 并发修改可能使本轮已越过的快照失效；额外从最新端扫一遍，避免持续写入时空转。
			if skipped && !rescanned {
				before, rescanned, retry, delay = nil, true, 0, 150*time.Millisecond
				continue
			}
			return
		}
		skipped = skipped || missed
		before, retry, delay = next, 0, 150*time.Millisecond
	}
}

func isDigestLockBusy(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	code := sqliteErr.Code() & 0xff
	return code == sqlite3.SQLITE_BUSY || code == sqlite3.SQLITE_LOCKED
}

func waitForDigestBatch(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}
