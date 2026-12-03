package syncer

import (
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
	"omnimail/internal/storage"
)

func sortUIDsForSync(uids []imap.UID, incremental bool) {
	if incremental {
		sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
		return
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] > uids[j] })
}

func advanceMailboxLastUID(db *sql.DB, mbID string, nextLastUID uint32, validity *uint32) error {
	if nextLastUID == 0 {
		return nil
	}
	query := `UPDATE remote_mailboxes SET last_uid=MAX(last_uid,?), updated_at=? WHERE id=?`
	args := []any{nextLastUID, time.Now().UnixMilli(), mbID}
	if validity != nil {
		query += ` AND uid_validity=?`
		args = append(args, *validity)
	}
	_, err := db.Exec(query, args...)
	return err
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
	initialPrefix := true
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

	batches, cli, err := planMemoryBoundedBatches(cli, mb, opts, targetUIDs)
	if err != nil {
		return nil, cli, 0, 0, err
	}
	for _, batchUIDs := range batches {
		bodySec := &imap.FetchItemBodySection{Peek: true}
		fetched, nextCli, failedInBatch, batchErr := fetchBatchWithFallback(cli, db, acc, mb, batchUIDs, bodySec, opts)
		cli = nextCli
		if batchErr != nil && firstErr == nil {
			firstErr = batchErr
		}
		if failedInBatch > 0 {
			canAdvance = false
		}
		short := len(fetched) != len(batchUIDs)
		if short && batchErr == nil {
			canAdvance = false
			if firstErr == nil {
				firstErr = fmt.Errorf("远端未返回完整的邮件分片")
			}
		}
		sort.Slice(fetched, func(i, j int) bool {
			if incremental {
				return fetched[i].UID < fetched[j].UID
			}
			return fetched[i].UID > fetched[j].UID
		})
		batchIngestFailed := false
		var batchOldest uint32
		for i, fm := range fetched {
			raw := fm.FindBodySection(bodySec)
			if len(raw) == 0 {
				batchIngestFailed = true
				if firstErr == nil {
					firstErr = fmt.Errorf("UID=%d 没有返回正文", fm.UID)
				}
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
				expectedUIDValidity: opts.ExpectedUIDValidity,
				onUpdated: func(id string) {
					if opts.Changes != nil {
						opts.Changes.updated = append(opts.Changes.updated, id)
					}
				},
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
			if batchOldest == 0 || u32 < batchOldest {
				batchOldest = u32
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
		if !incremental && initialPrefix {
			// 首轮只交接完整的连续分片；更低 UID 可以已入库，但不能跳过失败的中间分片。
			initialPrefix = batchErr == nil && !short && !batchIngestFailed
			if initialPrefix {
				lowestSucceeded = batchOldest
			}
		}
		if incremental && canAdvance && len(batchUIDs) > 0 {
			batchMax := uint32(batchUIDs[len(batchUIDs)-1])
			if batchMax > highestContiguous {
				highestContiguous = batchMax
				if err := advanceMailboxLastUID(db, mbID, batchMax, opts.ExpectedUIDValidity); err != nil {
					canAdvance = false
					if firstErr == nil {
						firstErr = err
					}
				}
			}
		}
		if bus != nil && mb.LocalFolder == "inbox" {
			reportInboxProgress()
		}
		if cli == nil || batchErr != nil && isConnectionLevelError(batchErr) && opts.Reconnect == nil {
			break
		}
	}
	return addedIDs, cli, highestContiguous, lowestSucceeded, firstErr
}
