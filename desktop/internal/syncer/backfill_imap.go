package syncer

import (
	"context"
	"errors"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

type backfillMailboxRow struct {
	RemoteID, ID, AccountID, RemoteName, LocalFolder string
	UIDValidity, OldestUID, LastUID, TotalCount      uint32
	Exhausted                                        bool
}

func backfillSingleMailboxIMAP(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager,
	hooks PipelineHooks, mb backfillMailboxRow, limit int, download *imapDownload, report func(backfillStep)) error {
	cfg, acc, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, mb.AccountID)
	if err != nil {
		return err
	}
	reconnect := backfillIMAPDialer(ctx, cfg)
	cli, err := dialIMAPIfActive(ctx, reconnect)
	if err != nil {
		return err
	}
	defer func() { closeIMAPQuietly(cli, ctx.Err() != nil) }()
	cli, err = backfillMailboxIMAPWithClient(ctx, cli, reconnect, sess, hooks, acc, mb, limit, download, report)
	return err
}

func backfillIMAPDialer(ctx context.Context, cfg mailproto.EndpointConfig) imapReconnectFunc {
	return func() (*imapclient.Client, error) {
		dialCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		return mailproto.ConnectIMAP(dialCtx, cfg, nil)
	}
}

func backfillMailboxIMAPWithClient(ctx context.Context, cli *imapclient.Client, reconnect imapReconnectFunc,
	sess *profilemgr.Session, hooks PipelineHooks, acc accounts.EmailAccountDTO,
	mb backfillMailboxRow, limit int, download *imapDownload, report func(backfillStep)) (*imapclient.Client, error) {
	sel, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "历史 SELECT", func() (*imap.SelectData, error) {
		return cli.Select(mb.RemoteName, &imap.SelectOptions{ReadOnly: true}).Wait()
	})
	if err != nil {
		return cli, err
	}
	if err := alignBackfillValidity(ctx, sess.DB, &mb, sel.UIDValidity, sel.NumMessages); err != nil {
		return cli, err
	}
	generation := sel.UIDValidity
	disc := mailproto.DiscoveredMailbox{RemoteName: mb.RemoteName, LocalFolder: mb.LocalFolder}
	opts := syncMailboxOptions{Ctx: ctx, download: download, ProfileDir: sess.ProfileDir, Reconnect: reconnect, ExpectedUIDValidity: &generation}
	// 没有持久检查点时从可见全集重新确认；本地最小 UID 可能来自不连续的定向补齐。
	oldest := mb.OldestUID
	store := func(ctx context.Context, oldest uint32, exhausted bool) (backfillStep, error) {
		return saveBackfillProgress(ctx, sess.DB, mb, oldest, sel.NumMessages, exhausted)
	}
	if sel.NumMessages == 0 || oldest == 1 {
		step, err := store(ctx, oldest, true)
		report(step)
		return cli, err
	}
	var uids []imap.UID
	uids, cli, err = queryOlderRemoteUIDs(cli, disc, opts, sel, oldest, limit)
	if err != nil {
		return cli, err
	}
	batch, exhausted := pickOlderUIDBatch(uids, oldest, limit)
	if len(batch) == 0 {
		step, err := store(ctx, oldest, true)
		report(step)
		return cli, err
	}
	chunks, cli, err := planMemoryBoundedBatches(cli, disc, &opts, batch)
	if err != nil {
		return cli, err
	}
	for i, chunk := range chunks {
		if err := ctx.Err(); err != nil {
			return cli, err
		}
		var step backfillStep
		var confirmed uint32
		step, confirmed, cli, err = ingestIMAPHistoryChunk(cli, sess, hooks, acc, mb, disc, opts, chunk)
		// 已提交的连续前缀即使被暂停也要保存，漂移的 UID 代际仍会拒绝写入。
		if confirmed > 0 {
			saveCtx, cancel := context.WithTimeout(sess.Ctx, 5*time.Second)
			saved, saveErr := store(saveCtx, confirmed, exhausted && i == len(chunks)-1 && err == nil)
			cancel()
			step.merge(saved)
			err = errors.Join(err, saveErr)
		}
		report(step)
		if err != nil {
			return cli, err
		}
	}
	return cli, nil
}
