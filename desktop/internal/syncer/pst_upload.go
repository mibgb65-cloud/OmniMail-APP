package syncer

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/accounts"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

type PSTProgress struct {
	Total, Uploaded, Existing, Folders int
	Path, Failure                      string
}

type pstTransfer struct {
	db           *sql.DB
	blobs        *storage.BlobStore
	cli          *imapclient.Client
	account, job string
	report       func(PSTProgress)
	progress     PSTProgress
}

func UploadPST(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, account, job string, report func(PSTProgress)) error {
	key := folderAccount{sess.DB, account}
	if _, busy := folderOperations.LoadOrStore(key, true); busy {
		return errors.New("此邮箱正在更新文件夹")
	}
	defer folderOperations.Delete(key)
	cfg, acc, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, account)
	if err != nil || acc.Protocol != "imap" || accounts.IsLocalArchive(acc) {
		return errors.New("无法使用该 IMAP 账户，请检查登录状态")
	}
	cli, err := dialIMAPIfActive(ctx, backfillIMAPDialer(ctx, cfg))
	if err != nil {
		return errors.New("无法连接 IMAP 服务器")
	}
	defer cli.Close()
	t := pstTransfer{db: sess.DB, blobs: sess.Blobs, cli: cli, account: account, job: job, report: report}
	return t.run(ctx)
}

func (t *pstTransfer) emit(failure string) {
	p := t.progress
	p.Failure = failure
	t.report(p)
}

var errPSTStore = errors.New("无法更新 PST 同步记录")

func (t *pstTransfer) run(ctx context.Context) error {
	folders, err := t.folders(ctx)
	if err != nil {
		return errPSTStore
	}
	for _, f := range folders {
		t.progress.Total += f.count
	}
	t.emit("")
	if err = t.prepareFolders(ctx, folders); err != nil {
		return err
	}
	for _, f := range folders {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		t.progress.Path = f.path
		if f.cloud == "" {
			t.emit("IMAP 文件夹不可用，请检查名称、层级和创建权限")
			continue
		}
		if _, err = t.db.ExecContext(ctx, `UPDATE pst_folders SET cloud_id=? WHERE id=? AND account_id=?`, f.cloud, f.id, t.account); err != nil {
			return errPSTStore
		}
		t.progress.Folders++
		t.emit("")
		if f.count == 0 {
			continue
		}
		if err = t.uploadFolder(ctx, f); err != nil {
			return err
		}
	}
	return nil
}

func (t *pstTransfer) uploadFolder(ctx context.Context, f pstFolder) error {
	sel, err := runIMAPWithTimeout(ctx, t.cli, imapControlCmdTimeout, "SELECT", func() (*imap.SelectData, error) { return t.cli.Select(f.remote, nil).Wait() })
	if err != nil || sel.UIDValidity == 0 {
		t.emit("IMAP 服务器无法打开目标文件夹")
		return nil
	}
	box := t.account + ":" + f.remote
	res, err := t.db.ExecContext(ctx, `UPDATE remote_mailboxes SET uid_validity=? WHERE id=? AND account_id=? AND local_folder=? AND uid_validity IN(0,?)`, sel.UIDValidity, box, t.account, f.cloud, sel.UIDValidity)
	if err != nil {
		return errPSTStore
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.emit("云端目录已更改，请先同步邮箱再重试")
		return nil
	}
	after := ""
	for {
		batch, err := t.batch(ctx, f.id, after)
		if err != nil {
			return errPSTStore
		}
		if len(batch) == 0 {
			return nil
		}
		for _, m := range batch {
			if err := ctx.Err(); err != nil {
				return err
			}
			after = m.id
			uid, existing, err := t.uploadOne(ctx, f, m, sel)
			if err != nil {
				var status *imap.Error
				if errors.As(err, &status) {
					t.emit("服务器拒绝上传，请检查邮箱空间、单封大小和写入权限")
					continue
				}
				return err
			}
			if err = t.bind(ctx, m, f, uid, sel.UIDValidity); err != nil {
				return err
			}
			if existing {
				t.progress.Existing++
			} else {
				t.progress.Uploaded++
			}
			t.emit("")
		}
	}
}

func (t *pstTransfer) uploadOne(ctx context.Context, f pstFolder, m pstMessage, sel *imap.SelectData) (imap.UID, bool, error) {
	if sel.NumMessages > 0 || m.pending {
		uid, err := t.search(ctx, m.rfc)
		if err != nil {
			return 0, false, errors.New("服务器未能核实目标目录中的重复邮件")
		}
		if uid != 0 {
			return uid, true, nil
		}
	}
	raw, err := t.blobs.GetRawEML(m.sha)
	if err != nil || len(raw) == 0 {
		return 0, false, errors.New("无法读取本地 PST 邮件原件")
	}
	if err = t.markPending(ctx, f, m); err != nil {
		return 0, false, err
	}
	data, err := runIMAPWithTimeout(ctx, t.cli, 3*time.Minute, "APPEND", func() (*imap.AppendData, error) {
		opts := &imap.AppendOptions{Time: time.UnixMilli(m.received)}
		if !m.unread {
			opts.Flags = []imap.Flag{imap.FlagSeen}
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
		return 0, false, errors.New("IMAP 上传中断，服务器尚未确认")
	}
	if data != nil && data.UID > 0 && data.UIDValidity == sel.UIDValidity {
		return data.UID, false, nil
	}
	uid, err := t.search(ctx, m.rfc)
	if err != nil || uid == 0 {
		return 0, false, errors.New("无法确认已上传邮件的远端编号")
	}
	return uid, false, nil
}
