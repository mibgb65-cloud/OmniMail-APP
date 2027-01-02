package mailimport

import (
	"context"
	"database/sql"
	"runtime"
	"strings"
	"sync"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

type rawWorkItem struct {
	parsed       *mailproto.ParsedEmail
	preParsed    bool
	archiveLabel string
	missingID    string
	flags        localFlags
	pst          *pstSource
	sourceLabel  string
	raw          []byte
	modTime      time.Time
	subdir       string
	fileDone     bool
	fileBytes    int64
	readErr      error
}

type preparedWork struct {
	missingID   string
	sourceLabel string
	msg         preparedMessage
	fileDone    bool
	fileBytes   int64
	markerOnly  bool
}

type RunDeps struct {
	fox             *foxReader
	openOriginals   func(ctx context.Context, account, email string) *syncer.ImportReader
	missing         *missingCopies
	archiveName     string
	previous        *accountIndex
	UploadPST       PSTUpload
	DB              *sql.DB
	Blobs           *storage.BlobStore
	AccountEmail    string
	PhishingEnabled bool
	BatchSize       int
	Workers         int
	OnProgress      func(JobSnapshot)
	OnBatchImported func(accountID string, addedIDs []string)
}

// RunImport 执行一次可取消、可断点续导的批量 EML/MBOX/PST 导入任务。
func RunImport(ctx context.Context, jobID string, req ImportRequest, deps RunDeps) JobSnapshot {
	snap := JobSnapshot{
		JobID:           jobID,
		UploadRequested: req.UploadPST,
		Status:          StatusScanning,
		AccountID:       strings.TrimSpace(req.AccountID),
		TargetFolder:    AllowedTargetFolder(strings.TrimSpace(req.TargetFolder)),
		StartedAtMs:     time.Now().UnixMilli(),
	}
	emitProgress(deps.OnProgress, snap)

	files, summary, err := ScanPaths(ctx, req.Paths)
	if err != nil {
		return finalizeSnapshot(snap, StatusCancelled, "", deps.OnProgress)
	}
	snap.TotalFiles = summary.TotalFiles
	snap.TotalBytes = summary.TotalBytes
	return runFiles(ctx, snap, req, deps, files, summary.PSTCount)
}

func runFiles(ctx context.Context, snap JobSnapshot, req ImportRequest, deps RunDeps, files []DiscoveredFile, pstCount int) JobSnapshot {
	if len(files) == 0 {
		return finalizeSnapshot(snap, StatusFailed, "在所选位置找不到可导入的邮件文件", deps.OnProgress)
	}

	if req.UploadPST && (pstCount == 0 || deps.UploadPST == nil || !canUploadPST(deps.DB, snap.AccountID)) {
		return finalizeSnapshot(snap, StatusFailed, "请选择 PST 文件和 IMAP 邮箱后再上传", deps.OnProgress)
	}
	dedup, err := deps.dedupFor(ctx, snap.AccountID, req.SkipDuplicates || req.UploadPST)
	if ctx.Err() != nil {
		return finalizeSnapshot(snap, StatusCancelled, "", deps.OnProgress)
	}
	if err != nil {
		return finalizeSnapshot(snap, StatusFailed, "准备导入记录失败，请重试", deps.OnProgress)
	}
	labels, err := loadLabelResolver(deps.DB)
	if err != nil {
		return finalizeSnapshot(snap, StatusFailed, "加载标签失败，请重试", deps.OnProgress)
	}

	var baseLabels []string
	if cleanTag := strings.TrimSpace(req.TagLabelName); cleanTag != "" {
		baseLabels = append(baseLabels, cleanTag)
	}
	opts := prepareOptions{
		keepFolders:      req.KeepFolders,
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

	if deps.fox == nil {
		deps.fox = &foxReader{}
	}
	defer deps.fox.close()
	writer, closeWriter := newImportWriter(ctx, deps.DB)
	defer closeWriter()
	for _, group := range originalFirst(files) {
		if ctx.Err() != nil || snap.Status != StatusRunning {
			break
		}
		runGroup(ctx, &snap, req, deps, group, workerCount, batchSize, opts, dedup, labels, writer)
	}
	if ctx.Err() == nil && snap.Status == StatusRunning {
		deps.fox.recover(ctx, &snap, deps, dedup, labels, opts)
	}

	if ctx.Err() == nil && req.UploadPST && snap.Status == StatusRunning && (snap.PSTFolders > 0 || snap.ImportedCount+snap.SkippedDuplicate > 0) {
		uploadPST(ctx, &snap, deps)
	}
	if ctx.Err() != nil && snap.Status == StatusRunning {
		return finalizeSnapshot(snap, StatusCancelled, "", deps.OnProgress)
	}
	if snap.Status == StatusRunning {
		return finalizeSnapshot(snap, StatusCompleted, "", deps.OnProgress)
	}
	return finalizeSnapshot(snap, snap.Status, snap.ErrorMessage, deps.OnProgress)
}

func runGroup(ctx context.Context, snap *JobSnapshot, req ImportRequest, deps RunDeps, files []DiscoveredFile,
	workerCount, batchSize int, opts prepareOptions, dedup *dedupIndex, labels *labelResolver, writer txStarter) {
	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()

	// 解析器空闲时才接收下一份原件，避免多封大附件排队占用内存。
	workCh := make(chan rawWorkItem)
	prepCh := make(chan preparedWork, workerCount)

	var prodWG sync.WaitGroup
	prodWG.Go(func() {
		defer close(workCh)
		produceSourceItems(runCtx, files, workCh, deps.fox, workerCount)
	})

	var workerWG sync.WaitGroup
	for range workerCount {
		workerWG.Go(func() { runPrepareWorker(runCtx, workCh, prepCh, deps.Blobs, dedup, opts) })
	}

	go func() {
		workerWG.Wait()
		close(prepCh)
	}()

	consumePreparedStream(runCtx, runCancel, snap, prepCh, writer, batchSize, req.MarkAsRead, dedup, labels, deps)
	runCancel()
	prodWG.Wait()
	workerWG.Wait()
}
