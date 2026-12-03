package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

const (
	syncBatchSize    = 25
	maxInitialPerBox = 150
)

func syncSingleMailbox(
	cli *imapclient.Client,
	db *sql.DB,
	blobs *storage.BlobStore,
	hooks PipelineHooks,
	bus *events.Bus,
	acc accounts.EmailAccountDTO,
	mb mailproto.DiscoveredMailbox,
) ([]string, error) {
	added, _, err := syncSingleMailboxWithOptions(cli, db, blobs, hooks, bus, acc, mb, syncMailboxOptions{})
	return added, err
}

func syncSingleMailboxWithOptions(
	cli *imapclient.Client,
	db *sql.DB,
	blobs *storage.BlobStore,
	hooks PipelineHooks,
	bus *events.Bus,
	acc accounts.EmailAccountDTO,
	mb mailproto.DiscoveredMailbox,
	opts syncMailboxOptions,
) ([]string, *imapclient.Client, error) {
	if opts.Changes == nil && bus != nil {
		var changes syncMessageChanges
		opts.Changes = &changes
		added, conn, err := syncSingleMailboxWithOptions(cli, db, blobs, hooks, bus, acc, mb, opts)
		emitSyncMailDelta(bus, db, events.MailDeltaPayload{
			AccountID: acc.ID, AddedIDs: added, UpdatedIDs: changes.updated, RemovedIDs: changes.removed,
		})
		return added, conn, err
	}
	mbID := acc.ID + ":" + mb.RemoteName
	sel, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "SELECT "+mb.RemoteName, func() (*imap.SelectData, error) {
		return cli.Select(mb.RemoteName, &imap.SelectOptions{ReadOnly: true}).Wait()
	})
	if err != nil {
		return nil, cli, fmt.Errorf("SELECT %s 失败: %w", mb.RemoteName, err)
	}

	var prevValidity, prevLastUID, prevOldestUID, prevTotal uint32
	_ = db.QueryRow(`SELECT uid_validity, last_uid, oldest_uid, total_count FROM remote_mailboxes WHERE id=?`, mbID).
		Scan(&prevValidity, &prevLastUID, &prevOldestUID, &prevTotal)
	validityReset := prevValidity > 0 && sel.UIDValidity > 0 && prevValidity != sel.UIDValidity
	if validityReset {
		if err := resetMailboxMessages(db, acc.ID, mbID, mb.RemoteName, opts.Changes); err != nil {
			return nil, cli, err
		}
		prevLastUID, prevOldestUID = 0, 0
	}
	if sel.NumMessages == 0 && prevTotal > 0 && !validityReset {
		if err := resetMailboxMessages(db, acc.ID, mbID, "", opts.Changes); err != nil {
			return nil, cli, err
		}
	}

	nowMs := time.Now().UnixMilli()
	if validityReset {
		_, _ = db.Exec(`UPDATE remote_mailboxes SET uid_validity=?, last_uid=0, oldest_uid=0, history_exhausted=0, total_count=?, updated_at=? WHERE id=?`, sel.UIDValidity, sel.NumMessages, nowMs, mbID)
	}
	_, _ = db.Exec(`
		INSERT INTO remote_mailboxes(id, account_id, remote_name, local_folder, uid_validity, last_uid, oldest_uid, history_exhausted, total_count, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
		ON CONFLICT(id) DO UPDATE SET local_folder=excluded.local_folder, uid_validity=excluded.uid_validity, total_count=excluded.total_count, updated_at=excluded.updated_at
	`, mbID, acc.ID, mb.RemoteName, mb.LocalFolder, sel.UIDValidity, prevLastUID, prevOldestUID, sel.NumMessages, nowMs)

	if sel.NumMessages == 0 {
		updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, 0, 0, 0, 0)
		return nil, cli, nil
	}

	var targetUIDs []imap.UID
	incremental := prevLastUID > 0
	if !incremental {
		targetUIDs, err = discoverInitialUIDs(opts.Ctx, cli, acc.OfflineWindowDays, sel.NumMessages)
		if err != nil {
			return nil, cli, err
		}
	} else {
		if flagErr := syncExistingFlagsWithContext(opts.Ctx, cli, db, acc.ID, mbID, prevLastUID, opts.Changes); flagErr != nil {
			AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "warn", "flags-sync", 0, fmt.Sprintf("文件夹 %s 同步状态标志异常", mb.RemoteName), flagErr.Error())
			if isConnectionLevelError(flagErr) {
				nextCli, nextSel, rErr := reconnectAndSelectMailbox(opts.Ctx, cli, opts.Reconnect, mb.RemoteName)
				if rErr != nil {
					return nil, cli, fmt.Errorf("同步标志断连后重连失败: %w", flagErr)
				}
				cli, sel = nextCli, nextSel
			}
		}
		if shouldSkipIncrementalDiscovery(prevLastUID, sel.UIDNext) {
			return nil, cli, nil
		}
		targetUIDs, cli, err = discoverIncrementalUIDs(opts.Ctx, cli, mb.RemoteName, prevLastUID, opts.Reconnect)
		if err != nil {
			return nil, cli, err
		}
	}

	if len(targetUIDs) == 0 {
		return nil, cli, nil
	}
	if !incremental {
		sortUIDsForSync(targetUIDs, false)
		if len(targetUIDs) > maxInitialPerBox {
			targetUIDs = targetUIDs[:maxInitialPerBox]
		}
	} else {
		sortUIDsForSync(targetUIDs, true)
	}

	addedIDs, cli, highestContiguous, lowestSucceeded, firstErr := fetchAndIngestTargetUIDs(
		cli, db, blobs, hooks, bus, acc, mb, mbID, targetUIDs, incremental, opts,
	)
	if !incremental {
		if firstErr == nil && highestContiguous > 0 {
			updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, highestContiguous, lowestSucceeded, len(targetUIDs), sel.NumMessages)
		} else if lowestSucceeded > 0 {
			updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, 0, lowestSucceeded, len(addedIDs), sel.NumMessages)
		}
	} else if highestContiguous > prevLastUID {
		updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, highestContiguous, lowestSucceeded, len(addedIDs), sel.NumMessages)
	}
	return addedIDs, cli, firstErr
}

func discoverInitialUIDs(ctx context.Context, cli *imapclient.Client, offlineDays int, numMessages uint32) ([]imap.UID, error) {
	if offlineDays < 0 {
		offlineDays = 90
	}
	criteria := &imap.SearchCriteria{}
	if offlineDays > 0 {
		criteria.Since = time.Now().AddDate(0, 0, -offlineDays)
	}
	sData, sErr := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "INITIAL UID SEARCH", func() (*imap.SearchData, error) {
		return cli.UIDSearch(criteria, nil).Wait()
	})
	if sErr == nil && sData != nil {
		return sData.AllUIDs(), nil
	}
	if sErr != nil && isConnectionLevelError(sErr) {
		return nil, fmt.Errorf("首次同步检索 UID 列表失败: %w", sErr)
	}
	var allSeq imap.SeqSet
	start := uint32(1)
	if numMessages > maxInitialPerBox {
		start = numMessages - maxInitialPerBox + 1
	}
	allSeq.AddRange(start, numMessages)
	fMsgs, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "INITIAL UID FETCH", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(allSeq, &imap.FetchOptions{UID: true}).Collect()
	})
	if err != nil {
		return nil, fmt.Errorf("首次同步拉取 UID 列表失败: %w", err)
	}
	uids := make([]imap.UID, 0, len(fMsgs))
	for _, fm := range fMsgs {
		if fm.UID > 0 {
			uids = append(uids, fm.UID)
		}
	}
	return uids, nil
}
