package mailimport

import (
	"context"
	"strings"
	"time"

	"omnimail/internal/apperr"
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
		snap.UploadSkipped = p.Skipped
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
	if err == syncer.ErrNeedsFolders {
		snap.AwaitingFolders = true
		return
	}
	if err != nil && ctx.Err() == nil {
		snap.UploadFailed++
		snap.Status = StatusFailed
		reason := strings.TrimRight(apperr.MessageOf(err, "上传到邮箱服务器失败，请检查网络后重试"), "。.")
		snap.ErrorMessage = reason + "。邮件已保存在本机。"
		if len(snap.Failures) < MaxFailureRecords {
			snap.Failures = append(snap.Failures, FailedItem{Source: "IMAP", Reason: reason})
		}
	}
}
