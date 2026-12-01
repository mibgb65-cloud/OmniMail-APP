package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/search"
	"omnimail/internal/storage"
)

const maxFetchBatchBytes int64 = 20 * 1024 * 1024

func planMemoryBoundedBatches(ctx context.Context, cli *imapclient.Client, targetUIDs []imap.UID) [][]imap.UID {
	if len(targetUIDs) <= 1 {
		if len(targetUIDs) == 0 {
			return nil
		}
		return [][]imap.UID{targetUIDs}
	}
	sizes := make(map[imap.UID]int64, len(targetUIDs))
	if cli != nil && len(targetUIDs) > 4 {
		meta, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "UID FETCH RFC822.SIZE", func() ([]*imapclient.FetchMessageBuffer, error) {
			return cli.Fetch(buildCompactUIDSet(targetUIDs), &imap.FetchOptions{UID: true, RFC822Size: true}).Collect()
		})
		if err == nil {
			for _, m := range meta {
				if m.UID > 0 && m.RFC822Size > 0 {
					sizes[m.UID] = m.RFC822Size
				}
			}
		}
	}
	return splitUIDsByBatchAndBytes(targetUIDs, sizes)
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

func sortUIDsForSync(uids []imap.UID, incremental bool) {
	if incremental {
		sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
		return
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
}

func advanceMailboxLastUID(db *sql.DB, mbID string, nextLastUID uint32) {
	if nextLastUID == 0 {
		return
	}
	_, _ = db.Exec(
		`UPDATE remote_mailboxes SET last_uid = CASE WHEN last_uid < ? THEN ? ELSE last_uid END, updated_at=? WHERE id=?`,
		nextLastUID, nextLastUID, time.Now().UnixMilli(), mbID,
	)
}

func fetchAndIngestTargetUIDs(
	cli *imapclient.Client,
	db *sql.DB,
	blobs *storage.BlobStore,
	hooks PipelineHooks,
	bus *events.Bus,
	acc accounts.EmailAccountDTO,
	mb mailproto.DiscoveredMailbox,
	mbID string,
	targetUIDs []imap.UID,
	incremental bool,
	opts syncMailboxOptions,
) ([]string, *imapclient.Client, uint32, uint32, error) {
	var addedIDs []string
	var firstErr error
	var highestContiguous, lowestSucceeded uint32
	canAdvance := true
	source := IngestSourceInitial
	if incremental {
		source = IngestSourceIncremental
	}
	processed, total := 0, len(targetUIDs)

	reportInboxProgress := func() {
		if bus != nil && mb.LocalFolder == "inbox" {
			bus.Emit(events.SyncProgress, events.SyncProgressPayload{
				AccountID: acc.ID, Status: "syncing", Stage: "正在同步收件箱邮件…", Current: processed, Total: total,
			})
		}
	}
	reportInboxProgress()

	for _, batchUIDs := range planMemoryBoundedBatches(opts.Ctx, cli, targetUIDs) {
		bodySec := &imap.FetchItemBodySection{Peek: true}
		fetched, nextCli, failedInBatch, batchErr := fetchBatchWithFallback(cli, db, acc, mb, batchUIDs, bodySec, opts)
		cli = nextCli
		if batchErr != nil && firstErr == nil {
			firstErr = batchErr
		}
		if failedInBatch > 0 {
			canAdvance = false
		}
		sort.Slice(fetched, func(i, j int) bool {
			if incremental {
				return fetched[i].UID < fetched[j].UID
			}
			return fetched[i].UID > fetched[j].UID
		})
		batchIngestFailed := false
		for i, fm := range fetched {
			raw := fm.FindBodySection(bodySec)
			if len(raw) == 0 {
				fetched[i] = nil
				continue
			}
			mid, created, ingErr := IngestMessage(db, blobs, hooks, IngestInput{
				Source:    source,
				AccountID: acc.ID, AccountEmail: acc.Email, RemoteMailboxID: mbID,
				RemoteUID: uint32(fm.UID), Folder: mb.LocalFolder,
				IsUnread:   !slices.Contains(fm.Flags, imap.FlagSeen),
				IsStarred:  slices.Contains(fm.Flags, imap.FlagFlagged),
				ReceivedAt: fm.InternalDate, RawBytes: raw, SizeBytes: fm.RFC822Size,
			})
			// 单封入库后立即释放原始报文缓冲引用，降低大附件批次堆内存驻留峰值
			fetched[i] = nil
			if ingErr != nil {
				batchIngestFailed = true
				if firstErr == nil {
					firstErr = fmt.Errorf("入库 UID=%d 失败: %w", fm.UID, ingErr)
				}
				AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "error", "message-ingest", 0, fmt.Sprintf("文件夹 %s 邮件 UID=%d 入库失败", mb.RemoteName, fm.UID), ingErr.Error())
				continue
			}
			processed++
			u32 := uint32(fm.UID)
			if lowestSucceeded == 0 || u32 < lowestSucceeded {
				lowestSucceeded = u32
			}
			if !incremental && u32 > highestContiguous {
				highestContiguous = u32
			}
			if created && mid != "" {
				addedIDs = append(addedIDs, mid)
			}
		}
		if batchIngestFailed {
			canAdvance = false
		}
		if incremental && canAdvance && len(batchUIDs) > 0 {
			batchMax := uint32(batchUIDs[len(batchUIDs)-1])
			if batchMax > highestContiguous {
				highestContiguous = batchMax
				advanceMailboxLastUID(db, mbID, batchMax)
			}
		}
		if bus != nil && mb.LocalFolder == "inbox" {
			reportInboxProgress()
			counts, _ := search.GetFolderCounts(db, "")
			bus.Emit(events.MailDelta, events.MailDeltaPayload{AccountID: acc.ID, AddedIDs: addedIDs, FolderCounts: counts.Counts})
		}
		if batchErr != nil && isConnectionLevelError(batchErr) && opts.Reconnect == nil {
			break
		}
	}
	return addedIDs, cli, highestContiguous, lowestSucceeded, firstErr
}
