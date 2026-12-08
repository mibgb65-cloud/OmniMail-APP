package mailimport

import (
	"context"
	"time"
)

func consumePreparedStream(
	ctx context.Context,
	cancel context.CancelFunc,
	snap *JobSnapshot,
	prepCh <-chan preparedWork,
	batchSize int,
	markAsRead bool,
	dedup *dedupIndex,
	labels *labelResolver,
	deps RunDeps,
) {
	batch := make([]preparedMessage, 0, batchSize)
	pendingDelta := make([]string, 0, 500)
	lastEmit := time.Now()

	flushBatch := func(forceDelta bool) bool {
		if len(batch) > 0 {
			res, err := commitPreparedBatch(deps.DB, snap.AccountID, snap.TargetFolder, markAsRead, batch, dedup, labels)
			batch = batch[:0]
			if err != nil {
				snap.Status = StatusFailed
				snap.ErrorMessage = "批量写入数据库失败: " + err.Error()
				return false
			}
			snap.ImportedCount += len(res.importedIDs)
			snap.SkippedDuplicate += res.skipped
			for _, f := range res.failures {
				snap.FailedCount++
				if len(snap.Failures) < MaxFailureRecords {
					snap.Failures = append(snap.Failures, f)
				}
			}
			if len(res.importedIDs) > 0 {
				pendingDelta = append(pendingDelta, res.importedIDs...)
			}
		}
		if (forceDelta || len(pendingDelta) >= 500) && len(pendingDelta) > 0 {
			if deps.OnBatchImported != nil {
				ids := make([]string, len(pendingDelta))
				copy(ids, pendingDelta)
				deps.OnBatchImported(snap.AccountID, ids)
			}
			pendingDelta = pendingDelta[:0]
		}
		return true
	}

	for item := range prepCh {
		if item.fileDone {
			snap.ProcessedFiles++
			snap.ProcessedBytes += item.fileBytes
		}
		if !item.markerOnly {
			snap.DiscoveredMails++
			snap.CurrentSource = item.msg.sourceLabel
			batch = append(batch, item.msg)
		} else {
			snap.CurrentSource = item.sourceLabel
		}
		if len(batch) >= batchSize {
			if !flushBatch(false) {
				cancel()
				break
			}
		}
		if time.Since(lastEmit) >= 200*time.Millisecond {
			emitProgress(deps.OnProgress, *snap)
			lastEmit = time.Now()
		}
		if ctx.Err() != nil {
			break
		}
	}
	_ = flushBatch(true)
}

func finalizeSnapshot(snap JobSnapshot, status JobStatus, errMsg string, onProgress func(JobSnapshot)) JobSnapshot {
	snap.Status = status
	snap.ErrorMessage = errMsg
	snap.FinishedAtMs = time.Now().UnixMilli()
	snap.CurrentSource = ""
	emitProgress(onProgress, snap)
	return snap
}

func emitProgress(fn func(JobSnapshot), snap JobSnapshot) {
	if fn == nil {
		return
	}
	if len(snap.Failures) > 0 {
		copied := make([]FailedItem, len(snap.Failures))
		copy(copied, snap.Failures)
		snap.Failures = copied
	}
	fn(snap)
}
