package syncer

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
)

func fetchIndividually(
	cli *imapclient.Client, db *sql.DB, acc accounts.EmailAccountDTO, mb mailproto.DiscoveredMailbox,
	batchUIDs []imap.UID, bodySec *imap.FetchItemBodySection, opts syncMailboxOptions,
	out []*imapclient.FetchMessageBuffer, batchErr error,
) ([]*imapclient.FetchMessageBuffer, *imapclient.Client, int, error) {
	if batchErr != nil {
		AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "warn", "folder-sync", 0,
			fmt.Sprintf("文件夹 %s 批量拉取失败，降级为逐封拉取（%d 封）", mb.RemoteName, len(batchUIDs)), batchErr.Error())
		if opts.Reconnect != nil && (isConnectionLevelError(batchErr) || len(batchUIDs) > 1) {
			next, _, err := opts.reconnectMailbox(cli, mb.RemoteName)
			if err != nil {
				return out, nil, len(batchUIDs), fmt.Errorf("批次拉取失败且重连失败: %w", err)
			}
			cli = next
		} else if isConnectionLevelError(batchErr) {
			return out, cli, len(batchUIDs), batchErr
		}
		if opts.OnMissingUID != nil {
			batchUIDs = missingHistoryBodies(batchUIDs, out, bodySec)
		} else {
			out = nil
		}
	}
	var firstErr error
	failed := 0
	for i, uid := range batchUIDs {
		if opts.Ctx != nil && opts.Ctx.Err() != nil {
			return out, cli, failed + len(batchUIDs) - i, opts.Ctx.Err()
		}
		t0 := time.Now()
		single, err := fetchMessagesWithTimeout(opts.Ctx, cli, []imap.UID{uid}, bodySec, singleFetchTimeout)
		if err == nil {
			out = append(out, single...)
			if opts.OnMissingUID != nil && len(single) == 0 {
				// 单封也未返回时，用服务器成功返回的 UID 全集区分 EXPUNGE 和正文短返回。
				gone, verifyErr := verifyHistoryUIDGone(cli, opts, uid)
				if gone {
					opts.OnMissingUID(uid)
				} else if verifyErr != nil {
					return out, cli, failed + len(batchUIDs) - i, verifyErr
				}
			}
			continue
		}
		var status *imap.Error
		if opts.OnMissingUID != nil && errors.As(err, &status) &&
			(status.Code == imap.ResponseCodeNonExistent || status.Code == imap.ResponseCodeCorruption) {
			opts.OnMissingUID(uid)
			continue
		}
		failed++
		if firstErr == nil {
			firstErr = fmt.Errorf("UID=%d 拉取失败: %w", uid, err)
		}
		AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "error", "message-fetch", time.Since(t0).Milliseconds(),
			fmt.Sprintf("文件夹 %s 单封邮件 UID=%d 拉取失败", mb.RemoteName, uid), err.Error())
		if isConnectionLevelError(err) {
			if opts.Reconnect == nil {
				return out, cli, failed + len(batchUIDs) - i - 1, firstErr
			}
			next, _, err := opts.reconnectMailbox(cli, mb.RemoteName)
			if err != nil {
				return out, nil, failed + len(batchUIDs) - i - 1, fmt.Errorf("单封降级重连失败: %w", err)
			}
			cli = next
		}
	}
	return out, cli, failed, firstErr
}

func missingHistoryBodies(uids []imap.UID, msgs []*imapclient.FetchMessageBuffer, body *imap.FetchItemBodySection) []imap.UID {
	have := make(map[imap.UID]bool, len(msgs))
	for _, msg := range msgs {
		if len(msg.FindBodySection(body)) > 0 {
			have[msg.UID] = true
		}
	}
	var missing []imap.UID
	for _, uid := range uids {
		if !have[uid] {
			missing = append(missing, uid)
		}
	}
	return missing
}
