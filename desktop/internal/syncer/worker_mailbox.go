package syncer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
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
	var prevValidity, prevLastUID, prevOldestUID, prevTotal uint32
	var historyExhausted bool
	err := db.QueryRow(`SELECT uid_validity, last_uid, oldest_uid, total_count, history_exhausted FROM remote_mailboxes WHERE id=?`, mbID).
		Scan(&prevValidity, &prevLastUID, &prevOldestUID, &prevTotal, &historyExhausted)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, cli, err
	}
	exists := err == nil
	sel, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "SELECT "+mb.RemoteName, func() (*imap.SelectData, error) {
		return cli.Select(mb.RemoteName, &imap.SelectOptions{ReadOnly: true}).Wait()
	})
	if err != nil {
		return nil, cli, fmt.Errorf("SELECT %s 失败: %w", mb.RemoteName, err)
	}

	ctx := opts.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	known := backfillMailboxRow{ID: mbID, AccountID: acc.ID, RemoteName: mb.RemoteName, UIDValidity: prevValidity}
	reset, validity, err := storeSelectedIMAPMailbox(ctx, db, known, mb.LocalFolder, sel, exists, prevTotal, opts.Changes)
	if err != nil {
		return nil, cli, err
	}
	if reset {
		prevLastUID, prevOldestUID = 0, 0
	}
	opts.ExpectedUIDValidity = &validity
	opts.mailboxID = mbID
	if opts.bodyFailures == nil {
		opts.bodyFailures = &imapBodyFailures{}
	}
	opts.bodyFailures.begin(validity)
	defer func() {
		if imapContextErr(opts.Ctx) == nil {
			opts.bodyFailures.counts = opts.bodyFailures.next
		}
		opts.bodyFailures.next = nil
	}()

	if sel.NumMessages == 0 {
		return nil, cli, updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, 0, 0, 0, 0, validity, false)
	}
	var targetUIDs []imap.UID
	// 同步过的空邮箱还没有 UID，首次来信也要经过增量管线。
	incremental := prevLastUID > 0 || (exists && !reset && historyExhausted && prevOldestUID == 0)
	if !incremental {
		targetUIDs, err = discoverInitialUIDs(opts.Ctx, cli, acc.OfflineWindowDays, sel.NumMessages)
		if err != nil {
			return nil, cli, err
		}
	} else {
		if flagErr := syncExistingFlagsWithContext(opts.Ctx, cli, db, acc.ID, mbID, prevLastUID, opts.Changes); flagErr != nil {
			if err := imapCancellation(opts.Ctx, flagErr); err != nil {
				return nil, cli, err
			}
			AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "warn", "flags-sync", 0, fmt.Sprintf("文件夹 %s 同步状态标志异常", mb.RemoteName), flagErr.Error())
			if isConnectionLevelError(flagErr) {
				nextCli, nextSel, rErr := opts.reconnectMailbox(cli, mb.RemoteName)
				if rErr != nil {
					return nil, nextCli, fmt.Errorf("同步标志断连后重连失败: %w", rErr)
				}
				cli, sel = nextCli, nextSel
			}
		}
		uidNext := discoveryUIDNext(prevLastUID, prevTotal, sel)
		if shouldSkipIncrementalDiscovery(prevLastUID, uidNext) {
			return nil, cli, nil
		}
		targetUIDs, cli, err = discoverIncrementalUIDs(cli, mb.RemoteName, prevLastUID, uidNext, &opts)
		if err != nil {
			return nil, cli, err
		}
	}

	if len(targetUIDs) == 0 {
		return nil, cli, nil
	}
	if !incremental {
		sortUIDsForSync(targetUIDs, false)
		targetUIDs = slices.Compact(targetUIDs)
		if len(targetUIDs) > maxInitialPerBox {
			targetUIDs = targetUIDs[:maxInitialPerBox]
		}
	} else {
		sortUIDsForSync(targetUIDs, true)
	}

	addedIDs, cli, highestContiguous, lowestSucceeded, firstErr := fetchAndIngestTargetUIDs(
		cli, db, blobs, hooks, bus, acc, mb, mbID, targetUIDs, incremental, opts,
	)
	if err := imapContextErr(opts.Ctx); err != nil {
		return addedIDs, cli, err
	}
	if !incremental {
		if firstErr == nil && highestContiguous > 0 {
			firstErr = finishInitialIMAPSync(db, mbID, prevOldestUID, highestContiguous, lowestSucceeded, len(targetUIDs), sel, validity, opts.bodyFailures.highestSkipped)
		} else if lowestSucceeded > 0 && opts.bodyFailures.highestSkipped == 0 {
			firstErr = errors.Join(firstErr, updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, 0, lowestSucceeded, 0, sel.NumMessages, validity, false))
		}
	} else if highestContiguous > prevLastUID {
		firstErr = errors.Join(firstErr, updateMailboxSyncCursors(db, mbID, prevLastUID, prevOldestUID, highestContiguous, 0, 0, sel.NumMessages, validity, false))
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
