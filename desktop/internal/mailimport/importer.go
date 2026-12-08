package mailimport

import (
	"context"
	"database/sql"
	"runtime"
	"strings"
	"sync"
	"time"

	"omnimail/internal/storage"
)

type rawWorkItem struct {
	sourceLabel string
	raw         []byte
	modTime     time.Time
	subdir      string
	fileDone    bool
	fileBytes   int64
	readErr     error
}

type preparedWork struct {
	sourceLabel string
	msg         preparedMessage
	fileDone    bool
	fileBytes   int64
	markerOnly  bool
}

type RunDeps struct {
	DB              *sql.DB
	Blobs           *storage.BlobStore
	AccountEmail    string
	PhishingEnabled bool
	BatchSize       int
	Workers         int
	OnProgress      func(JobSnapshot)
	OnBatchImported func(accountID string, addedIDs []string)
}

// RunImport 执行一次可取消、可断点续导的批量 .eml/.mbox 导入任务。
func RunImport(ctx context.Context, jobID string, req ImportRequest, deps RunDeps) JobSnapshot {
	snap := JobSnapshot{
		JobID:        jobID,
		Status:       StatusScanning,
		AccountID:    strings.TrimSpace(req.AccountID),
		TargetFolder: AllowedTargetFolder(strings.TrimSpace(req.TargetFolder)),
		StartedAtMs:  time.Now().UnixMilli(),
	}
	emitProgress(deps.OnProgress, snap)

	files, summary, err := ScanPaths(ctx, req.Paths)
	if err != nil {
		return finalizeSnapshot(snap, StatusCancelled, "", deps.OnProgress)
	}
	snap.TotalFiles = summary.TotalFiles
	snap.TotalBytes = summary.TotalBytes
	if len(files) == 0 {
		return finalizeSnapshot(snap, StatusFailed, "所选路径中未找到 .eml 或 .mbox 邮件文件", deps.OnProgress)
	}

	dedup, err := loadDedupIndex(deps.DB, snap.AccountID, req.SkipDuplicates)
	if err != nil {
		return finalizeSnapshot(snap, StatusFailed, "加载去重索引失败: "+err.Error(), deps.OnProgress)
	}
	labels, err := loadLabelResolver(deps.DB)
	if err != nil {
		return finalizeSnapshot(snap, StatusFailed, "加载标签表失败: "+err.Error(), deps.OnProgress)
	}

	var baseLabels []string
	if cleanTag := strings.TrimSpace(req.TagLabelName); cleanTag != "" {
		baseLabels = append(baseLabels, cleanTag)
	}
	opts := prepareOptions{
		accountID:        snap.AccountID,
		accountEmail:     deps.AccountEmail,
		phishingEnabled:  deps.PhishingEnabled,
		targetFolder:     snap.TargetFolder,
		baseLabels:       baseLabels,
		mapSubdirToLabel: req.MapSubdirsToLabels,
	}

	snap.Status = StatusRunning
	emitProgress(deps.OnProgress, snap)

	workerCount := deps.Workers
	if workerCount <= 0 {
		workerCount = min(max(runtime.NumCPU()/2, 2), 4)
	}
	batchSize := deps.BatchSize
	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}

	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()

	workCh := make(chan rawWorkItem, workerCount*4)
	prepCh := make(chan preparedWork, workerCount*4)

	var prodWG sync.WaitGroup
	prodWG.Add(1)
	go func() {
		defer prodWG.Done()
		defer close(workCh)
		produceSourceItems(runCtx, files, workCh)
	}()

	var workerWG sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		workerWG.Add(1)
		go runPrepareWorker(runCtx, workCh, prepCh, deps.Blobs, dedup, opts, &workerWG)
	}

	go func() {
		workerWG.Wait()
		close(prepCh)
	}()

	consumePreparedStream(runCtx, runCancel, &snap, prepCh, batchSize, req.MarkAsRead, dedup, labels, deps)
	runCancel()
	prodWG.Wait()
	workerWG.Wait()

	if ctx.Err() != nil && snap.Status == StatusRunning {
		return finalizeSnapshot(snap, StatusCancelled, "", deps.OnProgress)
	}
	if snap.Status == StatusRunning {
		return finalizeSnapshot(snap, StatusCompleted, "", deps.OnProgress)
	}
	return finalizeSnapshot(snap, snap.Status, snap.ErrorMessage, deps.OnProgress)
}

func runPrepareWorker(
	ctx context.Context,
	workCh <-chan rawWorkItem,
	prepCh chan<- preparedWork,
	blobs *storage.BlobStore,
	dedup *dedupIndex,
	opts prepareOptions,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	for item := range workCh {
		if ctx.Err() != nil {
			return
		}
		var out preparedWork
		switch {
		case item.readErr != nil:
			out = preparedWork{
				msg:       preparedMessage{sourceLabel: item.sourceLabel, err: item.readErr},
				fileDone:  item.fileDone,
				fileBytes: item.fileBytes,
			}
		case item.raw == nil && item.fileDone:
			out = preparedWork{
				sourceLabel: item.sourceLabel,
				fileDone:    true,
				fileBytes:   item.fileBytes,
				markerOnly:  true,
			}
		default:
			pm := prepareRawMessage(blobs, dedup, opts, item.sourceLabel, item.raw, item.modTime, item.subdir)
			out = preparedWork{
				msg:       pm,
				fileDone:  item.fileDone,
				fileBytes: item.fileBytes,
			}
		}
		select {
		case prepCh <- out:
		case <-ctx.Done():
			return
		}
	}
}
