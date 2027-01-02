package syncer

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

func CreateIMAPFolder(sess *profilemgr.Session, tm *oauth.TokenManager, account, parent, name string) (mailfolders.Folder, error) {
	name = strings.TrimSpace(name)
	if err := mailfolders.CheckInput(account, parent, name); err != nil {
		return mailfolders.Folder{}, err
	}
	var result mailfolders.Folder
	err := withFolderClient(sess, tm, account, func(ctx context.Context, cli *imapclient.Client) error {
		var err error
		result, err = createIMAPFolder(ctx, sess.DB, cli, account, parent, name)
		return err
	})
	return result, err
}

func withFolderClient(sess *profilemgr.Session, tm *oauth.TokenManager, account string, run func(context.Context, *imapclient.Client) error) error {
	key := folderAccount{sess.DB, account}
	if _, busy := folderOperations.LoadOrStore(key, true); busy {
		return apperr.New(apperr.CodeInvalidInput, "正在更新此邮箱的文件夹，请稍后重试")
	}
	defer folderOperations.Delete(key)
	ctx, cancel := context.WithTimeout(sess.Ctx, 45*time.Second)
	defer cancel()
	cfg, _, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, account)
	if err != nil {
		return err
	}
	cli, err := dialIMAPIfActive(ctx, backfillIMAPDialer(ctx, cfg))
	if err != nil {
		return apperr.New(apperr.CodeNetworkOffline, "连接邮箱失败，请检查网络与邮箱登录状态")
	}
	defer cli.Close()
	return run(ctx, cli)
}

func listIMAPFolders(ctx context.Context, cli *imapclient.Client) ([]mailproto.DiscoveredMailbox, error) {
	return runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "LIST", func() ([]mailproto.DiscoveredMailbox, error) { return mailproto.DiscoverMailboxes(cli) })
}

func createIMAPFolder(ctx context.Context, db *sql.DB, cli *imapclient.Client, account, parent, name string) (mailfolders.Folder, error) {
	var empty mailfolders.Folder
	boxes, err := listIMAPFolders(ctx, cli)
	if err != nil {
		return empty, apperr.New(apperr.CodeNetworkOffline, "读取邮箱文件夹失败，请稍后重试")
	}
	path, err := mailfolders.CreatePath(db, boxes, account, parent, name)
	if err != nil {
		return empty, err
	}
	if err = createAndSubscribe(ctx, cli, path); err != nil {
		return empty, err
	}
	started := time.Now()
	boxes, err = listIMAPFolders(ctx, cli)
	if err == nil {
		err = mailfolders.Reconcile(ctx, db, account, boxes, started)
	}
	if err == nil {
		folders, listErr := mailfolders.List(db)
		if listErr == nil {
			for _, f := range folders {
				if f.AccountID == account && f.Path == path && f.Present {
					return f, nil
				}
			}
		}
	}
	return empty, apperr.New(apperr.CodeNetworkOffline, "服务器已创建文件夹，请同步邮箱以刷新列表")
}

func createAndSubscribe(ctx context.Context, cli *imapclient.Client, path string) error {
	if err := runIMAPActionWithTimeout(ctx, cli, imapControlCmdTimeout, "CREATE", func() error { return cli.Create(path, nil).Wait() }); err != nil {
		return apperr.New(apperr.CodeInvalidInput, "邮箱未确认创建，请刷新文件夹并检查名称与权限")
	}
	// 部分客户端仅显示订阅目录。订阅为可选项，CREATE 的结果以重新列举为准。
	_ = runIMAPActionWithTimeout(ctx, cli, imapControlCmdTimeout, "SUBSCRIBE", func() error { return cli.Subscribe(path).Wait() })
	return nil
}
