package syncer

import (
	"context"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

// 只用本次 LIST 确认的目标。已有目录消失时不能改成新建，新建重名时也不能改为合并。
func (t *pstTransfer) applyTarget(ctx context.Context, plan *ImportSyncPlan, folders []*pstFolder, boxes []mailproto.DiscoveredMailbox) error {
	target := *t.approval.destination
	plan.setTargets(folders, boxes)
	if target.Create != t.create || (target.FolderID == "" && plan.Delimiter != t.approval.Delimiter) {
		return errImportChanged
	}
	remote, delim, err := plan.resolve(target, boxes)
	if err != nil {
		return err
	}
	plan.Missing = nil
	if target.Create {
		path := remote
		if delim != "" {
			path = strings.ReplaceAll(path, delim, "/")
		}
		var localID string
		err = t.db.QueryRowContext(ctx, `SELECT coalesce((SELECT id FROM pst_folders WHERE account_id=? AND cloud_id='' AND path=? COLLATE NOCASE),'')`, t.account, path).Scan(&localID)
		if err != nil {
			return errPSTStore
		}
		for _, f := range folders {
			if f.id == localID {
				localID = ""
				break
			}
		}
		if localID != "" {
			return apperr.New(apperr.CodeInvalidInput, "此位置已有本机文件夹，请更换名称")
		}
		plan.Missing = []string{remote}
	}
	for _, f := range folders {
		for _, m := range f.messages {
			if m.pending != "" && m.pending != t.account+":"+remote {
				return apperr.New(apperr.CodeInvalidInput, "上次同步尚未确认，请先同步到上次选择的文件夹")
			}
		}
		f.remote, f.missing = remote, plan.Missing
	}
	return nil
}

// 逐封确认后再整理本机目录。其他批次、失败的邮件、子目录和规则仍可保留原位置。
func (t *pstTransfer) finishTarget(ctx context.Context, folders []*pstFolder) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return errPSTStore
	}
	defer tx.Rollback()
	for i := len(folders) - 1; i >= 0; i-- {
		f := folders[i]
		if f.bound != "" || f.cloud == f.id || !mailfolders.IsCustom(f.id) {
			continue
		}
		if err = mailfolders.FinishImportFolder(tx, t.account, f.id, f.path, t.job, t.folder != ""); err != nil {
			return errPSTStore
		}
	}
	return tx.Commit()
}
