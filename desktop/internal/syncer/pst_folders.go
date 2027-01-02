package syncer

import (
	"context"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
)

func (t *pstTransfer) prepareFolders(ctx context.Context, folders []*pstFolder) error {
	started := time.Now()
	boxes, err := listIMAPFolders(ctx, t.cli)
	if err != nil {
		return apperr.New(apperr.CodeNetworkOffline, "无法读取邮箱文件夹")
	}
	plan := t.plan(folders, boxes)
	if t.approval != nil && (t.approval.stamp != plan.stamp || time.Now().After(t.approval.expires)) {
		return errImportChanged
	}
	chosen := t.approval != nil && t.approval.destination != nil
	if chosen {
		if err = t.applyTarget(ctx, &plan, folders, boxes); err != nil {
			return err
		}
	}
	if len(plan.Missing) > 0 && t.approval == nil {
		return ErrNeedsFolders
	}
	if t.create && t.approval != nil && len(plan.Missing) > 0 {
		for _, name := range plan.Missing {
			if err := ctx.Err(); err != nil {
				return err
			}
			t.progress.Path = name
			t.emit("")
			if err = createAndSubscribe(ctx, t.cli, name); err != nil && chosen {
				return err
			}
		}
		started = time.Now()
		boxes, err = listIMAPFolders(ctx, t.cli)
		if err != nil {
			return apperr.New(apperr.CodeNetworkOffline, "无法确认邮箱文件夹，请稍后重试")
		}
		catalog := newImportCatalog(boxes)
		for _, f := range folders {
			if chosen {
				box, ok := catalog.names[f.remote]
				if !ok || box.NoSelect || box.LocalFolder != "custom" {
					return errImportChanged
				}
				continue
			}
			name, missing := catalog.match(f)
			if name != f.remote || len(missing) > 0 {
				f.remote = ""
			}
		}
	}
	if err = mailfolders.Reconcile(ctx, t.db, t.account, boxes, started); err != nil {
		return errPSTStore
	}
	ids := map[string]string{}
	for _, box := range boxes {
		if !box.NoSelect && (mailfolders.IsCustom(box.LocalFolder) || mailfolders.IsStandardTarget(box.LocalFolder)) {
			ids[box.RemoteName] = box.LocalFolder
		}
	}
	for _, f := range folders {
		f.cloud = ids[f.remote]
		if chosen {
			if f.cloud == "" {
				return errImportChanged
			}
			continue
		}
		if f.cloud != "" && f.cloud != f.id && (len(f.missing) == 0 || t.create) {
			if err = mailfolders.LinkImport(ctx, t.db, t.account, f.id, f.path, f.cloud); err != nil {
				return errImportChanged
			}
			f.id = f.cloud
		}
	}
	return nil
}

func (t *pstTransfer) run(ctx context.Context) error {
	folders, err := t.folders(ctx)
	if err != nil {
		return errPSTStore
	}
	for _, f := range folders {
		t.progress.Total += len(f.messages)
	}
	t.emit("")
	if err = t.prepareFolders(ctx, folders); err != nil {
		return err
	}
	chosen := t.approval != nil && t.approval.destination != nil
	t.selected = ""
	for _, f := range folders {
		if err := ctx.Err(); err != nil {
			return err
		}
		t.progress.Path = f.path
		if f.remote != "" && len(f.missing) > 0 && !t.create {
			t.progress.Skipped += len(f.messages)
			t.emit("")
			continue
		}
		if f.cloud == "" {
			t.emit("目标文件夹不可用，请检查名称、层级和创建权限")
			continue
		}
		if !chosen || t.progress.Folders == 0 {
			t.progress.Folders++
		}
		t.emit("")
		if err = t.uploadFolder(ctx, *f); err != nil {
			return err
		}
	}
	if chosen {
		return t.finishTarget(ctx, folders)
	}
	return nil
}
