package syncer

import (
	"context"
	"database/sql"
	"strings"
	"sync"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

// 同一账户的目录操作按云端顺序执行。其他账户、读信与写信仍可并行。
var folderOperations sync.Map

type folderAccount struct {
	db      *sql.DB
	account string
}

func ManageIMAPFolder(sess *profilemgr.Session, tm *oauth.TokenManager, account, id, name string, remove bool) error {
	f, err := mailfolders.Lookup(sess.DB, account, id)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if !remove {
		if err = mailfolders.CheckInput(account, id, name); err != nil {
			return err
		}
	}
	return withFolderClient(sess, tm, account, func(ctx context.Context, cli *imapclient.Client) error {
		return changeIMAPFolder(ctx, sess.DB, cli, f, name, remove)
	})
}

func changeIMAPFolder(ctx context.Context, db *sql.DB, cli *imapclient.Client, f mailfolders.Folder, name string, remove bool) error {
	boxes, err := listIMAPFolders(ctx, cli)
	if err != nil {
		return apperr.New(apperr.CodeNetworkOffline, "读取邮箱文件夹失败，请稍后重试")
	}
	target, err := mailfolders.PlanChange(db, f, boxes, name, remove)
	if err != nil {
		return err
	}
	if remove {
		status, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "STATUS", func() (*imap.StatusData, error) {
			return cli.Status(f.Path, &imap.StatusOptions{NumMessages: true}).Wait()
		})
		if err != nil || status == nil || status.NumMessages == nil {
			return apperr.New(apperr.CodeNetworkOffline, "无法确认文件夹是否为空，请稍后重试")
		}
		if *status.NumMessages != 0 {
			return apperr.New(apperr.CodeInvalidInput, "文件夹中仍有邮件，请先移出邮件")
		}
		err = runIMAPActionWithTimeout(ctx, cli, imapControlCmdTimeout, "DELETE", func() error { return cli.Delete(f.Path).Wait() })
		if err != nil {
			return apperr.New(apperr.CodeInvalidInput, "邮箱未确认删除，请刷新文件夹并检查权限")
		}
		return mailfolders.ForgetEmpty(db, f)
	}
	err = runIMAPActionWithTimeout(ctx, cli, imapControlCmdTimeout, "RENAME", func() error { return cli.Rename(f.Path, target, nil).Wait() })
	if err != nil {
		return apperr.New(apperr.CodeInvalidInput, "邮箱未确认重命名，请刷新文件夹并检查权限")
	}
	remote := map[string]bool{}
	refreshed, listErr := listIMAPFolders(ctx, cli)
	if listErr == nil {
		for _, box := range refreshed {
			remote[box.RemoteName] = true
		}
	}
	if err = mailfolders.RenameLocal(db, f, target, remote); err != nil {
		return apperr.New(apperr.CodeInvalidInput, "服务器已改名，请同步文件夹并检查关联规则")
	}
	_ = runIMAPActionWithTimeout(ctx, cli, imapControlCmdTimeout, "SUBSCRIBE", func() error { return cli.Subscribe(target).Wait() })
	return nil
}
