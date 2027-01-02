package mailimport

import (
	"context"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders/importpath"
)

func consumePreparedStream(
	ctx context.Context,
	cancel context.CancelFunc,
	snap *JobSnapshot,
	prepCh <-chan preparedWork,
	writer txStarter,
	batchSize int,
	markAsRead bool,
	dedup *dedupIndex,
	labels *labelResolver,
	deps RunDeps,
) {
	batch := make([]preparedMessage, 0, batchSize)
	const maxBatchTextBytes = 24 << 20
	batchTextBytes := 0
	pendingDelta := make([]string, 0, 500)
	lastEmit := time.Now()
	missingBodies := make(map[string]int)
	missingPaths := make(map[string]string)

	flushBatch := func(forceDelta bool) bool {
		if len(batch) > 0 {
			res, err := commitPreparedBatch(ctx, writer, snap, markAsRead, batch, dedup, labels, deps.archiveName)
			clear(batch)
			batch = batch[:0]
			batchTextBytes = 0
			if err != nil {
				snap.Status = StatusFailed
				snap.ErrorMessage = apperr.MessageOf(err, "保存导入邮件失败，请检查磁盘空间后重试")
				return false
			}
			snap.ImportedCount += len(res.importedIDs)
			snap.SkippedDuplicate += res.skipped
			snap.UpdatedCount += res.updated
			snap.IncompleteCount += res.incomplete
			snap.TextOnlyCount += res.textOnly
			deps.missing.track(snap, res.copies)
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
		switch {
		case item.msg.flags.removed:
			snap.ExcludedCount++
		case item.missingID != "":
			snap.DiscoveredMails++
			key := normalizeRFCKey(item.missingID)
			missingBodies[key]++
			if item.msg.path != "" {
				missingPaths[key] = item.msg.path
			}
		case item.msg.err == errFoxCache:
			snap.UnavailableCount++
		case !item.markerOnly:
			switch p := item.msg.pst; {
			case p != nil && p.skip:
				snap.SkippedNonMail++
				continue
			case p != nil && p.folder:
				snap.PSTFolders++
			default:
				snap.DiscoveredMails++
			}
			if item.msg.flags.textOnly && deps.missing != nil {
				if path := deps.missing.folder(item.msg.rfcClean); path != "" && (item.msg.path == "" || item.msg.path == "INBOX" || importpath.Role(path) == "") {
					item.msg.path = path
				}
			}
			deps.missing.rememberDuplicate(ctx, deps.DB, snap.AccountID, item.msg)
			snap.CurrentSource = item.msg.sourceLabel
			batch = append(batch, item.msg)
			if parsed := item.msg.parsed; parsed != nil {
				batchTextBytes += len(parsed.BodyText) + len(parsed.RawHeaders) + len(item.msg.sanitized)
			}
		default:
			snap.CurrentSource = item.sourceLabel
		}
		if len(batch) >= batchSize || batchTextBytes >= maxBatchTextBytes {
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
	// 同一封邮件可同时出现在多个文件夹，等所有可用副本写入后再统计缺少正文的邮件。
	for id, count := range missingBodies {
		if deps.missing.remember(id, missingPaths[id], dedup.HasRFC(id)) {
			snap.MissingBodyCount++
			count--
		}
		snap.SkippedDuplicate += count
	}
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
	fn(cloneSnapshot(snap))
}
