package syncer

import (
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/mailproto"
)

const maxFetchBatchBytes int64 = 20 * 1024 * 1024

func planMemoryBoundedBatches(cli *imapclient.Client, mb mailproto.DiscoveredMailbox, opts syncMailboxOptions,
	targetUIDs []imap.UID) ([][]imap.UID, *imapclient.Client, error) {
	var sizes map[imap.UID]int64
	if cli != nil && len(targetUIDs) > 4 {
		meta, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "UID FETCH RFC822.SIZE", func() ([]*imapclient.FetchMessageBuffer, error) {
			return cli.Fetch(buildCompactUIDSet(targetUIDs), &imap.FetchOptions{UID: true, RFC822Size: true}).Collect()
		})
		if ctxErr := imapContextErr(opts.Ctx); ctxErr != nil {
			return nil, cli, ctxErr
		}
		if isConnectionLevelError(err) {
			next, _, err := opts.reconnectMailbox(cli, mb.RemoteName)
			if err != nil {
				return nil, nil, err
			}
			// 大小预取只是优化；恢复连接后按封数拆分即可，不重复请求失败的预取。
			cli = next
		} else if err == nil {
			sizes = make(map[imap.UID]int64, len(meta))
			for _, msg := range meta {
				if msg.UID > 0 && msg.RFC822Size > 0 {
					sizes[msg.UID] = msg.RFC822Size
				}
			}
		}
	}
	return splitUIDsByBatchAndBytes(targetUIDs, sizes), cli, nil
}

func splitUIDsByBatchAndBytes(targetUIDs []imap.UID, sizes map[imap.UID]int64) [][]imap.UID {
	var batches [][]imap.UID
	var cur []imap.UID
	var curBytes int64
	for _, u := range targetUIDs {
		sz := sizes[u]
		if len(cur) > 0 && (len(cur) >= syncBatchSize || (sz > 0 && curBytes+sz > maxFetchBatchBytes)) {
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
