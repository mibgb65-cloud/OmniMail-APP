package syncer

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func sortUIDsForSync(uids []imap.UID, incremental bool) {
	if incremental {
		slices.Sort(uids)
	} else {
		sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
	}
}

func advanceMailboxLastUID(db *sql.DB, mbID string, next uint32, validity *uint32) error {
	query := `UPDATE remote_mailboxes SET last_uid=MAX(last_uid,?), updated_at=? WHERE id=?`
	args := []any{next, time.Now().UnixMilli(), mbID}
	if validity != nil {
		query += ` AND uid_validity=?`
		args = append(args, *validity)
	}
	res, err := db.Exec(query, args...)
	if err == nil {
		n, affectedErr := res.RowsAffected()
		err = affectedErr
		if err == nil && n != 1 {
			err = errBackfillMailboxChanged
		}
	}
	return err
}

func fetchAndIngestTargetUIDs(cli *imapclient.Client, db *sql.DB, blobs *storage.BlobStore, hooks PipelineHooks,
	bus *events.Bus, acc accounts.EmailAccountDTO, mb mailproto.DiscoveredMailbox, mbID string,
	targets []imap.UID, incremental bool, opts syncMailboxOptions) ([]string, *imapclient.Client, uint32, uint32, error) {
	var added []string
	var firstErr error
	var high, low uint32
	prefixOpen := true
	source := IngestSourceInitial
	if incremental {
		source = IngestSourceIncremental
	}
	processed := 0
	report := func() {
		if bus != nil && mb.LocalFolder == "inbox" {
			bus.Emit(events.SyncProgress, events.SyncProgressPayload{
				AccountID: acc.ID, Status: "syncing", Stage: "正在同步收件箱邮件…", Current: processed, Total: len(targets),
			})
		}
	}
	report()
	batches, cli, err := planMemoryBoundedBatches(cli, mb, &opts, targets)
	if err != nil {
		return nil, cli, 0, 0, err
	}
	opts.download = newIMAPDownload(bus, acc.ID, "sync")
	defer opts.download.close()
	for _, batch := range batches {
		if err := imapContextErr(opts.Ctx); err != nil {
			return added, cli, high, low, err
		}
		confirmed := make(map[imap.UID]bool, len(batch))
		var isolated []imap.UID
		opts.OnMissingUID = func(uid imap.UID) { confirmed[uid] = true }
		opts.OnIsolatedBody = func(uid imap.UID) {
			isolated = append(isolated, uid)
		}
		fetched, next, fetchErr := fetchMailboxBodies(cli, db, acc, mb, batch, opts)
		cli = next
		if err := imapContextErr(opts.Ctx); err != nil {
			return added, cli, high, low, err
		}
		ids, ingestErr := ingestOrdinaryIMAPBodies(db, blobs, hooks, acc, mb, mbID, source, opts, fetched, confirmed)
		added = append(added, ids...)
		if ingestErr == nil && fetchErr == nil {
			fetchErr = applyOrdinaryBodyBudget(db, opts, acc.ID, isolated, confirmed)
			if len(isolated) > 0 && opts.bodyFailures != nil && opts.bodyFailures.highestSkipped != 0 {
				emitBodyQueueProgress(bus, db, acc.ID)
			}
		}
		firstErr = firstSyncBatchError(firstErr, errors.Join(fetchErr, ingestErr))
		for _, uid := range batch {
			if !confirmed[uid] {
				prefixOpen = false
				if firstErr == nil {
					firstErr = fmt.Errorf("UID=%d 未确认拉取成功或已消失", uid)
				}
				continue
			}
			processed++
			if !incremental && prefixOpen {
				high, low = max(high, uint32(uid)), uint32(uid)
			}
		}
		// 增量只交接完整分片，首次失败时保留该分片原高水位。
		if incremental && prefixOpen && imapContextErr(opts.Ctx) == nil {
			checkpoint := uint32(batch[len(batch)-1])
			if err := checkpointOrdinaryIMAPBatch(db, mbID, checkpoint, opts); err != nil {
				prefixOpen = false
				firstErr = firstSyncBatchError(firstErr, err)
			} else {
				high = checkpoint
			}
		}
		report()
		if len(ids) > 0 && opts.Changes != nil && opts.Changes.onBatchAdded != nil {
			opts.Changes.onBatchAdded(ids)
		}
		if cli == nil || imapContextErr(opts.Ctx) != nil {
			break
		}
	}
	return added, cli, high, low, firstErr
}

func checkpointOrdinaryIMAPBatch(db *sql.DB, mbID string, checkpoint uint32, opts syncMailboxOptions) error {
	if opts.bodyFailures != nil && opts.ExpectedUIDValidity != nil {
		if skipped := opts.bodyFailures.highestSkipped; skipped != 0 {
			if err := reopenIMAPHistoryGap(db, mbID, checkpoint, *opts.ExpectedUIDValidity, skipped); err != nil {
				return err
			}
			opts.bodyFailures.highestSkipped = 0
			return nil
		}
	}
	return advanceMailboxLastUID(db, mbID, checkpoint, opts.ExpectedUIDValidity)
}

func firstSyncBatchError(first, next error) error {
	if first == nil || isConnectionLevelError(next) {
		return next
	}
	return first
}

func ingestOrdinaryIMAPBodies(db *sql.DB, blobs *storage.BlobStore, hooks PipelineHooks, acc accounts.EmailAccountDTO,
	mb mailproto.DiscoveredMailbox, mbID string, source IngestSource, opts syncMailboxOptions,
	fetched []imapBody, confirmed map[imap.UID]bool) ([]string, error) {
	var added []string
	var firstErr error
	for i, fm := range fetched {
		fetched[i] = imapBody{} // 不保留已处理的正文缓冲。
		if slices.Contains(fm.Flags, imap.FlagDeleted) {
			confirmed[fm.UID] = true
			continue
		}
		if confirmed[fm.UID] {
			continue
		}
		mid, created, err := IngestMessage(db, blobs, hooks, IngestInput{
			Source: source, AccountID: acc.ID, AccountEmail: acc.Email, RemoteMailboxID: mbID, profileDir: opts.ProfileDir,
			RemoteUID: uint32(fm.UID), Folder: mb.LocalFolder, IsUnread: !slices.Contains(fm.Flags, imap.FlagSeen),
			IsStarred: slices.Contains(fm.Flags, imap.FlagFlagged), ReceivedAt: fm.InternalDate,
			RawBytes: fm.raw, Parsed: fm.parsed, SizeBytes: fm.RFC822Size, expectedUIDValidity: opts.ExpectedUIDValidity,
			onUpdated: func(id string) {
				if opts.Changes != nil {
					opts.Changes.updated = append(opts.Changes.updated, id)
				}
			},
		})
		if err != nil {
			firstErr = firstSyncBatchError(firstErr, fmt.Errorf("入库 UID=%d 失败: %w", fm.UID, err))
			AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "error", "message-ingest", 0,
				fmt.Sprintf("文件夹 %s 邮件 UID=%d 入库失败", mb.RemoteName, fm.UID), err.Error())
			continue
		}
		if mid != "" {
			confirmed[fm.UID] = true
			if created {
				added = append(added, mid)
			}
		}
	}
	return added, firstErr
}
