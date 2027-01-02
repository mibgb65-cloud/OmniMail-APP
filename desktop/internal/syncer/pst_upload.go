package syncer

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/apperr"
	"omnimail/internal/storage"
)

type PSTProgress struct {
	Total, Uploaded, Existing, Folders, Skipped int
	Path, Failure                               string
}

type pstTransfer struct {
	db                                    *sql.DB
	blobs                                 *storage.BlobStore
	cli                                   *imapclient.Client
	account, job, email, endpoint, folder string
	profileDir                            string
	allKinds, create                      bool
	approval                              *ImportSyncPlan
	selected                              string
	selection                             *imap.SelectData
	report                                func(PSTProgress)
	progress                              PSTProgress
}

func (t *pstTransfer) emit(failure string) {
	p := t.progress
	p.Failure = failure
	if t.report != nil {
		t.report(p)
	}
}

func (t *pstTransfer) uploadFolder(ctx context.Context, f pstFolder) error {
	if len(f.messages) == 0 {
		return nil
	}
	box := t.account + ":" + f.remote
	if box != t.selected {
		t.selected = ""
		sel, err := runIMAPWithTimeout(ctx, t.cli, imapControlCmdTimeout, "SELECT", func() (*imap.SelectData, error) { return t.cli.Select(f.remote, nil).Wait() })
		if err != nil || sel.UIDValidity == 0 {
			t.emit("暂时无法打开邮箱中的文件夹")
			return nil
		}
		registered, err := rememberImportMailbox(ctx, t.db, t.account, f, sel.UIDValidity)
		if err != nil {
			return errPSTStore
		}
		if !registered {
			t.emit("邮箱文件夹已更改，请刷新后重试")
			return nil
		}
		t.selected = box
		t.selection = sel
	}
	for _, m := range f.messages {
		if err := ctx.Err(); err != nil {
			return err
		}
		if m.pending != "" && m.pending != box {
			t.emit("邮件在原文件夹的同步结果尚未确认")
			continue
		}
		if m.rfc == "" {
			m.rfc = importedRFC(m.sha)
		}
		uid, existing, err := t.uploadOne(ctx, f, m, t.selection)
		if err == nil {
			err = t.bind(ctx, m, f, uid, t.selection.UIDValidity, existing)
		}
		if err != nil {
			if errors.Is(err, errImportChanged) {
				t.emit("邮件已变动，请重新同步这封邮件")
				continue
			}
			if errors.Is(err, errImportConflict) || errors.Is(err, errMissingImport) {
				t.emit(err.Error())
				continue
			}
			var status *imap.Error
			if errors.As(err, &status) {
				if clear := t.clearPending(ctx, m.id); clear != nil {
					return clear
				}
				t.emit("邮箱拒绝接收邮件，请检查剩余空间和附件大小")
				continue
			}
			return err
		}
		if existing {
			t.progress.Existing++
		} else {
			t.progress.Uploaded++
		}
		t.emit("")
	}
	return nil
}

func (t *pstTransfer) uploadOne(ctx context.Context, f pstFolder, m pstMessage, sel *imap.SelectData) (imap.UID, bool, error) {
	uid, err := searchImportUID(ctx, t.cli, m.rfc)
	if errors.Is(err, errImportConflict) {
		return 0, false, err
	}
	if err != nil {
		return 0, false, apperr.New(apperr.CodeNetworkOffline, "暂时无法核对邮箱中的邮件，请稍后重试")
	}
	if uid != 0 {
		return uid, true, nil
	}
	raw, err := t.blobs.GetRawEML(m.sha)
	if err != nil || len(raw) == 0 {
		return 0, false, errMissingImport
	}
	raw = importUploadCopy(raw, m.rfc)
	if err = t.markPending(ctx, f, m); err != nil {
		return 0, false, err
	}
	data, err := runIMAPWithTimeout(ctx, t.cli, 3*time.Minute, "APPEND", func() (*imap.AppendData, error) {
		opts := &imap.AppendOptions{Time: time.UnixMilli(m.received)}
		if !m.unread {
			opts.Flags = []imap.Flag{imap.FlagSeen}
		}
		if m.starred {
			opts.Flags = append(opts.Flags, imap.FlagFlagged)
		}
		if f.cloud == "drafts" {
			opts.Flags = append(opts.Flags, imap.FlagDraft)
		}
		cmd := t.cli.Append(f.remote, int64(len(raw)), opts)
		_, writeErr := cmd.Write(raw)
		closeErr := cmd.Close()
		result, waitErr := cmd.Wait()
		if waitErr != nil {
			return nil, waitErr
		}
		if writeErr != nil {
			return nil, writeErr
		}
		return result, closeErr
	})
	if err != nil {
		var status *imap.Error
		if errors.As(err, &status) {
			return 0, false, status
		}
		return 0, false, apperr.New(apperr.CodeNetworkOffline, "同步中断，请稍后重试")
	}
	if data != nil && data.UID > 0 && data.UIDValidity == sel.UIDValidity {
		return data.UID, false, nil
	}
	uid, err = searchImportUID(ctx, t.cli, m.rfc)
	if err != nil || uid == 0 {
		return 0, false, apperr.New(apperr.CodeNetworkOffline, "暂时无法确认邮件是否已同步，请稍后重试")
	}
	return uid, false, nil
}
