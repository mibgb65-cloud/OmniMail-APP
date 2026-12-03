package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
)

const (
	batchFetchTimeout  = 45 * time.Second
	singleFetchTimeout = 20 * time.Second
)

// shouldSkipIncrementalDiscovery 判断是否可根据 SELECT 返回的 UIDNext 安全短路增量新邮件发现。
func shouldSkipIncrementalDiscovery(prevLastUID uint32, uidNext imap.UID) bool {
	return prevLastUID > 0 && uidNext > 0 && uint32(uidNext) <= prevLastUID+1
}

// discoverIncrementalUIDs 优先使用 UID SEARCH 发现大于 prevLastUID 的新邮件，不支持时再安全回退 UID FETCH。
func discoverIncrementalUIDs(
	cli *imapclient.Client,
	remoteName string,
	prevLastUID uint32,
	opts syncMailboxOptions,
) ([]imap.UID, *imapclient.Client, error) {
	ctx := opts.Ctx
	var newSet imap.UIDSet
	newSet.AddRange(imap.UID(prevLastUID+1), 0)

	sData, sErr := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "UID SEARCH", func() (*imap.SearchData, error) {
		return cli.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{newSet}}, nil).Wait()
	})
	if sErr == nil && sData != nil {
		return filterUIDsAfter(sData.AllUIDs(), prevLastUID), cli, nil
	}
	if sErr != nil && isConnectionLevelError(sErr) && opts.Reconnect != nil {
		nextCli, _, rErr := opts.reconnectMailbox(cli, remoteName)
		if rErr != nil {
			return nil, nextCli, fmt.Errorf("UID SEARCH 断连后重连失败: %w", rErr)
		}
		cli = nextCli
	} else if sErr != nil && isConnectionLevelError(sErr) {
		return nil, cli, sErr
	}

	fMsgs, fErr := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "UID FETCH", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(newSet, &imap.FetchOptions{UID: true}).Collect()
	})
	if fErr != nil {
		return nil, cli, fmt.Errorf("发现新邮件 UID 失败(SEARCH=%v): %w", sErr, fErr)
	}
	rawUIDs := make([]imap.UID, 0, len(fMsgs))
	for _, fm := range fMsgs {
		rawUIDs = append(rawUIDs, fm.UID)
	}
	return filterUIDsAfter(rawUIDs, prevLastUID), cli, nil
}

func filterUIDsAfter(uids []imap.UID, minExclusive uint32) []imap.UID {
	if len(uids) == 0 {
		return nil
	}
	seen := make(map[imap.UID]struct{}, len(uids))
	out := make([]imap.UID, 0, len(uids))
	for _, u := range uids {
		if uint32(u) <= minExclusive {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	return out
}

func fetchMessagesWithTimeout(
	ctx context.Context,
	cli *imapclient.Client,
	uids []imap.UID,
	bodySec *imap.FetchItemBodySection,
	timeout time.Duration,
) ([]*imapclient.FetchMessageBuffer, error) {
	if err := imapContextErr(ctx); err != nil {
		closeIMAPQuietly(cli, true)
		return nil, err
	}
	if cli == nil {
		return nil, fmt.Errorf("拉取邮件失败: IMAP 客户端未连接: %w", net.ErrClosed)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	set := buildCompactUIDSet(uids)
	type result struct {
		msgs []*imapclient.FetchMessageBuffer
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		msgs, err := cli.Fetch(set, &imap.FetchOptions{
			UID:          true,
			Flags:        true,
			InternalDate: true,
			RFC822Size:   true,
			BodySection:  []*imap.FetchItemBodySection{bodySec},
		}).Collect()
		ch <- result{msgs: msgs, err: err}
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case res := <-ch:
		return res.msgs, res.err
	case <-ctx.Done():
		closeIMAPQuietly(cli, true)
		return nil, ctx.Err()
	case <-timer.C:
		closeIMAPQuietly(cli, true)
		return nil, fmt.Errorf("拉取邮件超时(%s): %w", timeout, context.DeadlineExceeded)
	}
}

// fetchBatchWithFallback 优先整批拉取，失败时重连并降级为逐封拉取，记录单封失败日志但不阻塞其余成功邮件。
func fetchBatchWithFallback(
	cli *imapclient.Client,
	db *sql.DB,
	acc accounts.EmailAccountDTO,
	mb mailproto.DiscoveredMailbox,
	batchUIDs []imap.UID,
	bodySec *imap.FetchItemBodySection,
	opts syncMailboxOptions,
) ([]*imapclient.FetchMessageBuffer, *imapclient.Client, error) {
	fetched, fErr := fetchMessagesWithTimeout(opts.Ctx, cli, batchUIDs, bodySec, batchFetchTimeout)
	if fErr == nil && opts.OnMissingUID == nil {
		return fetched, cli, nil
	}
	if fErr == nil && len(missingIMAPBodies(batchUIDs, fetched, bodySec)) == 0 {
		return fetched, cli, nil
	}
	return fetchIndividually(cli, db, acc, mb, batchUIDs, bodySec, opts, fetched, fErr)
}

func (opts syncMailboxOptions) bodyFetchTimeout() time.Duration {
	if opts.singleBodyTimeout > 0 {
		return opts.singleBodyTimeout
	}
	return singleFetchTimeout
}
