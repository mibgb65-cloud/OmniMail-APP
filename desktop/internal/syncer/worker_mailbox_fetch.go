package syncer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
)

// shouldSkipIncrementalDiscovery 判断是否可根据 SELECT 返回的 UIDNext 安全短路增量新邮件发现。
func shouldSkipIncrementalDiscovery(prevLastUID uint32, uidNext imap.UID) bool {
	return prevLastUID > 0 && uidNext > 0 && uint32(uidNext) <= prevLastUID+1
}

// 每封邮件占用不同的正整数 UID。部分服务端移动后会把最大 UID 当作 UIDNEXT，
// 此时不能跳过发现，也不能用该值限定 FETCH 的范围，改走 UID SEARCH。
func discoveryUIDNext(prevLastUID, prevTotal uint32, sel *imap.SelectData) imap.UID {
	if uint32(sel.UIDNext) <= sel.NumMessages || sel.NumMessages > prevTotal && shouldSkipIncrementalDiscovery(prevLastUID, sel.UIDNext) {
		return 0
	}
	return sel.UIDNext
}

// 小范围增量一次查询 UID 和大小。UIDNEXT 只给出上界，缺号时必须通过 SEARCH 确认实际集合。
func discoverIncrementalUIDs(
	cli *imapclient.Client,
	remoteName string,
	prevLastUID uint32,
	uidNext imap.UID,
	opts *syncMailboxOptions,
) ([]imap.UID, *imapclient.Client, error) {
	count := int64(uidNext) - int64(prevLastUID) - 1
	if count > 0 && count <= syncBatchSize {
		candidates := make([]imap.UID, count)
		for i := range candidates {
			candidates[i] = imap.UID(prevLastUID) + 1 + imap.UID(i)
		}
		var err error
		opts.sizes, cli, err = fetchMailboxSizes(cli, remoteName, candidates, *opts)
		if err != nil {
			return nil, cli, err
		}
		if haveAllSizes(candidates, opts.sizes) {
			return candidates, cli, nil
		}
	}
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
	if len(batchUIDs) == 0 {
		return nil, cli, nil
	}
	fetched, metrics, fErr := fetchSections(opts.Ctx, cli, batchUIDs, []*imap.FetchItemBodySection{bodySec}, opts.fetchSize(batchUIDs), opts.bodyFetchTimeout(batchUIDs), opts.batch)
	if err := imapContextErr(opts.Ctx); err != nil {
		return nil, cli, err
	}
	if fErr == nil && (metrics.expected >= lazyMessageSize || metrics.duration >= 10*time.Second) {
		AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "info", "message-fetch", metrics.duration.Milliseconds(),
			fmt.Sprintf("文件夹 %s 已拉取 %d 封邮件", mb.RemoteName, len(fetched)), metrics.String())
	}
	// 仅一封的分片已经完整用过单封时限。直接核实故障，避免重复下载同一大文件。
	if len(batchUIDs) == 1 && errors.Is(fErr, context.DeadlineExceeded) {
		return confirmTimedOutBody(cli, db, acc.ID, mb, batchUIDs[0], bodySec, opts, metrics, fErr)
	}
	if fErr == nil && opts.OnMissingUID == nil {
		return fetched, cli, nil
	}
	if fErr == nil && len(missingIMAPBodies(batchUIDs, fetched, bodySec)) == 0 {
		return fetched, cli, nil
	}
	return fetchIndividually(cli, db, acc, mb, batchUIDs, bodySec, opts, fetched, fErr, metrics)
}
