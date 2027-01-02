package mailimport

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/mailimport/foxindex"
)

type SourceProgress struct {
	RecoveryInterrupted bool      `json:"recoveryInterrupted,omitempty"`
	Recovered           int       `json:"recovered,omitempty"`
	Updated             int       `json:"updated,omitempty"`
	TextOnly            int       `json:"textOnly,omitempty"`
	ArchiveName         string    `json:"archiveName,omitempty"`
	Client              string    `json:"client"`
	Name                string    `json:"name"`
	AccountID           string    `json:"accountId"`
	Status              JobStatus `json:"status"`
	Imported            int       `json:"imported"`
	Skipped             int       `json:"skipped"`
	Failed              int       `json:"failed"`
	MissingBody         int       `json:"missingBody,omitempty"`
	Incomplete          int       `json:"incomplete,omitempty"`
	Unavailable         int       `json:"unavailable,omitempty"`
}

type clientPart struct {
	connectedIMAP bool
	owner         string
	files         []DiscoveredFile
	email         string
	bytes         int64
}

// 一个后台任务串行处理来源。各来源使用目标邮箱自己的判重索引与日程身份，
// 只对外发出一次终态，关闭弹窗不影响队列，停止时不再启动下一份。
func runClients(ctx context.Context, job JobSnapshot, parts []clientPart, deps RunDeps) JobSnapshot {
	report := deps.OnProgress
	var lastReport time.Time
	deps.previous = &accountIndex{}
	order := clientOrder(job.Sources, parts)
	var hints map[string]*foxindex.FolderHints
	for pos, i := range order {
		part := parts[i]
		if ctx.Err() != nil {
			break
		}
		account := job.Sources[i].AccountID
		if deps.missing == nil {
			deps.missing = &missingCopies{source: make(map[string]missingCopy), partial: make(map[string]reportedQuality)}
			hints = sourceFolderHints(ctx, deps.DB, account, parts, order[pos:], job.Sources)
		}
		deps.fox = &foxReader{hints: hints[part.owner]}
		if part.priority() == foxIndexPriority && job.Sources[i].ArchiveName == "" && part.owner != "" && strings.EqualFold(part.owner, part.email) {
			deps.fox.pending = make(map[string]foxCandidate)
			deps.fox.connected = part.connectedIMAP
		}
		deps.missing.current, deps.missing.owner = i, part.owner
		req := ImportRequest{
			AccountID: account, TargetFolder: "inbox", SkipDuplicates: true, KeepFolders: true,
			MarkAsRead: !part.files[0].Kind.OutlookStore(),
		}
		snap := JobSnapshot{JobID: job.JobID, Status: StatusScanning, AccountID: account, TargetFolder: req.TargetFolder,
			StartedAtMs: job.StartedAtMs, TotalFiles: len(part.files), TotalBytes: part.bytes}
		deps.AccountEmail = part.email
		deps.archiveName = job.Sources[i].ArchiveName
		// 小文件很多时也只按固定频率复制并发送整份进度，最终结果始终立即发送。
		deps.OnProgress = func(next JobSnapshot) {
			startingRecovery := next.RecoveryTotal > 0 && next.RecoveryDone == 0
			if startingRecovery || (next.Status == StatusRunning || next.Status == StatusScanning) && time.Since(lastReport) >= 200*time.Millisecond {
				emitProgress(report, combine(job, next, i))
				lastReport = time.Now()
			}
		}
		deps.OnProgress(snap)
		next := runFiles(ctx, snap, req, deps, part.files, 0)
		if next.Status == StatusFailed {
			next.FailedCount++
			next.Failures = append(next.Failures, FailedItem{Source: job.Sources[i].Name, Reason: next.ErrorMessage})
			deps.previous = &accountIndex{}
		}
		job = combine(job, next, i)
		deps.missing.applyCorrections(&job)
		if pos+1 == len(order) || job.Sources[order[pos+1]].AccountID != account || ctx.Err() != nil {
			deps.missing.resolve(&job, deps.previous.index)
			deps.missing = nil
		}
		if next.Status == StatusCancelled {
			break
		}
	}
	if ctx.Err() != nil {
		return finalizeSnapshot(job, StatusCancelled, "", report)
	}
	if job.FailedCount+job.MissingBodyCount+job.UnavailableCount > 0 && job.ImportedCount+job.UpdatedCount+job.SkippedDuplicate == 0 {
		return finalizeSnapshot(job, StatusFailed, "未能导入邮件，请查看各邮箱的导入结果", report)
	}
	return finalizeSnapshot(job, StatusCompleted, "", report)
}

func combine(base, next JobSnapshot, i int) JobSnapshot {
	base.Status = StatusRunning
	base.AccountID = next.AccountID
	base.CurrentSource = next.CurrentSource
	base.ProcessedFiles += next.ProcessedFiles
	base.ProcessedBytes += next.ProcessedBytes
	base.DiscoveredMails += next.DiscoveredMails
	base.ExcludedCount += next.ExcludedCount
	base.ImportedCount += next.ImportedCount
	base.UpdatedCount += next.UpdatedCount
	base.RecoveryDone, base.RecoveryTotal = next.RecoveryDone, next.RecoveryTotal
	base.RecoveredCount += next.RecoveredCount
	base.SkippedDuplicate += next.SkippedDuplicate
	base.FailedCount += next.FailedCount
	base.MissingBodyCount += next.MissingBodyCount
	base.UnavailableCount += next.UnavailableCount
	base.IncompleteCount += next.IncompleteCount
	base.TextOnlyCount += next.TextOnlyCount
	base.PSTFolders += next.PSTFolders
	base.SkippedNonMail += next.SkippedNonMail
	row := &base.Sources[i]
	row.Status = next.Status
	row.TextOnly = next.TextOnlyCount
	row.Updated = next.UpdatedCount
	row.Recovered = next.RecoveredCount
	row.RecoveryInterrupted = next.recoveryInterrupted
	if row.Status == StatusCompleted && next.FailedCount+next.MissingBodyCount+next.UnavailableCount != 0 && next.ImportedCount+next.UpdatedCount+next.SkippedDuplicate == 0 {
		row.Status = StatusFailed
	}
	row.Imported, row.Skipped, row.Failed = next.ImportedCount, next.SkippedDuplicate, next.FailedCount
	row.MissingBody, row.Unavailable, row.Incomplete = next.MissingBodyCount, next.UnavailableCount, next.IncompleteCount
	for _, failure := range next.Failures {
		if len(base.Failures) >= MaxFailureRecords {
			break
		}
		if row.Client != "" {
			failure.Source = row.Client + " · " + row.Name + " / " + failure.Source
		}
		base.Failures = append(base.Failures, failure)
	}
	return base
}
