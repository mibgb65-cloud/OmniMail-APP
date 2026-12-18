package mailimport

import (
	"context"
	"time"

	"omnimail/internal/syncer"
)

type PSTUpload func(context.Context, string, string, func(syncer.PSTProgress)) error

func uploadPST(ctx context.Context, snap *JobSnapshot, deps RunDeps) {
	snap.Uploading = true
	snap.CurrentSource = ""
	emitProgress(deps.OnProgress, *snap)
	last := time.Now()
	err := deps.UploadPST(ctx, snap.AccountID, snap.JobID, func(p syncer.PSTProgress) {
		snap.UploadTotal = p.Total
		snap.CurrentSource = p.Path
		snap.UploadedCount = p.Uploaded
		snap.AlreadyRemote = p.Existing
		snap.CloudFolders = p.Folders
		if p.Failure != "" {
			snap.UploadFailed++
			if len(snap.Failures) < MaxFailureRecords {
				snap.Failures = append(snap.Failures, FailedItem{Source: p.Path, Reason: p.Failure})
			}
		}
		if time.Since(last) >= 200*time.Millisecond {
			emitProgress(deps.OnProgress, *snap)
			last = time.Now()
		}
	})
	snap.Uploading = false
	if err != nil && ctx.Err() == nil {
		snap.UploadFailed++
		snap.Status = StatusFailed
		snap.ErrorMessage = err.Error() + "。邮件已保存在本机。"
		if len(snap.Failures) < MaxFailureRecords {
			snap.Failures = append(snap.Failures, FailedItem{Source: "IMAP", Reason: err.Error()})
		}
	}
}
