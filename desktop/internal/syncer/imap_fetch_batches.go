package syncer

import (
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/mailproto"
)

const maxFetchBatchBytes int64 = 20 * 1024 * 1024

func planMemoryBoundedBatches(cli *imapclient.Client, mb mailproto.DiscoveredMailbox, opts *syncMailboxOptions,
	targetUIDs []imap.UID) ([][]imap.UID, *imapclient.Client, error) {
	if cli != nil && !haveAllSizes(targetUIDs, opts.sizes) {
		var err error
		opts.sizes, cli, err = fetchMailboxSizes(cli, mb.RemoteName, targetUIDs, *opts)
		if err != nil {
			return nil, cli, err
		}
	}
	return splitUIDsByBatchAndBytes(targetUIDs, opts.sizes), cli, nil
}

func haveAllSizes(uids []imap.UID, sizes map[imap.UID]int64) bool {
	for _, uid := range uids {
		if sizes[uid] <= 0 {
			return false
		}
	}
	return true
}

func fetchMailboxSizes(cli *imapclient.Client, remoteName string, uids []imap.UID, opts syncMailboxOptions) (map[imap.UID]int64, *imapclient.Client, error) {
	meta, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "UID FETCH RFC822.SIZE", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(buildCompactUIDSet(uids), &imap.FetchOptions{UID: true, RFC822Size: true}).Collect()
	})
	if ctxErr := imapContextErr(opts.Ctx); ctxErr != nil {
		return nil, cli, ctxErr
	}
	if isConnectionLevelError(err) {
		next, _, reconnectErr := opts.reconnectMailbox(cli, remoteName)
		return nil, next, reconnectErr
	}
	if err != nil {
		return nil, cli, nil // 服务端拒绝大小查询时仍可按封数分批。
	}
	sizes := make(map[imap.UID]int64, len(meta))
	for _, msg := range meta {
		if msg.UID > 0 && msg.RFC822Size > 0 {
			sizes[msg.UID] = msg.RFC822Size
		}
	}
	return sizes, cli, nil
}

func splitUIDsByBatchAndBytes(targetUIDs []imap.UID, sizes map[imap.UID]int64) [][]imap.UID {
	var batches [][]imap.UID
	var cur []imap.UID
	var curBytes int64
	for _, u := range targetUIDs {
		sz := sizes[u]
		large := sz >= lazyMessageSize || (len(cur) == 1 && sizes[cur[0]] >= lazyMessageSize)
		if len(cur) > 0 && (large || len(cur) >= syncBatchSize || (sz > 0 && curBytes+sz > maxFetchBatchBytes)) {
			batches = append(batches, cur)
			cur, curBytes = nil, 0
		}
		cur = append(cur, u)
		curBytes += sz
	}
	if len(cur) > 0 {
		batches = append(batches, cur)
	}
	return batches
}
