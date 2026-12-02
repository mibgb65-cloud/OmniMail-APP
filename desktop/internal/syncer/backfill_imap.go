package syncer

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

type backfillMailboxRow struct {
	RemoteID    string
	ID          string
	AccountID   string
	RemoteName  string
	LocalFolder string
	UIDValidity uint32
	OldestUID   uint32
	LastUID     uint32
	TotalCount  uint32
}

func queryOlderRemoteUIDs(ctx context.Context, cli *imapclient.Client, oldestUID uint32, numMessages uint32) ([]imap.UID, error) {
	if oldestUID == 0 {
		sData, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "BACKFILL UID SEARCH ALL", func() (*imap.SearchData, error) {
			return cli.UIDSearch(&imap.SearchCriteria{}, nil).Wait()
		})
		if err == nil && sData != nil {
			return sData.AllUIDs(), nil
		}
		var allSeq imap.SeqSet
		allSeq.AddRange(1, numMessages)
		fMsgs, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "BACKFILL UID FETCH ALL", func() ([]*imapclient.FetchMessageBuffer, error) {
			return cli.Fetch(allSeq, &imap.FetchOptions{UID: true}).Collect()
		})
		if err != nil {
			return nil, err
		}
		out := make([]imap.UID, 0, len(fMsgs))
		for _, fm := range fMsgs {
			if fm.UID > 0 {
				out = append(out, fm.UID)
			}
		}
		return out, nil
	}

	var rangeSet imap.UIDSet
	rangeSet.AddRange(imap.UID(1), imap.UID(oldestUID-1))
	sData, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "BACKFILL UID SEARCH RANGE", func() (*imap.SearchData, error) {
		return cli.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{rangeSet}}, nil).Wait()
	})
	if err == nil && sData != nil {
		return sData.AllUIDs(), nil
	}
	fMsgs, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "BACKFILL UID FETCH RANGE", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(rangeSet, &imap.FetchOptions{UID: true}).Collect()
	})
	if err != nil {
		return nil, err
	}
	out := make([]imap.UID, 0, len(fMsgs))
	for _, fm := range fMsgs {
		if fm.UID > 0 && uint32(fm.UID) < oldestUID {
			out = append(out, fm.UID)
		}
	}
	return out, nil
}

func backfillSingleMailboxIMAP(
	ctx context.Context,
	sess *profilemgr.Session,
	tm *oauth.TokenManager,
	hooks PipelineHooks,
	mb backfillMailboxRow,
	limit int,
) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	epCfg, accDTO, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, mb.AccountID)
	if err != nil {
		return 0, err
	}
	cli, err := mailproto.ConnectIMAP(ctx, epCfg, nil)
	if err != nil {
		return 0, err
	}
	defer func() { closeIMAPQuietly(cli, false) }()

	reconnect := func() (*imapclient.Client, error) {
		return mailproto.ConnectIMAP(ctx, epCfg, nil)
	}
	fetched, nextCli, err := backfillMailboxIMAPWithClient(ctx, cli, reconnect, sess, hooks, accDTO, mb, limit)
	cli = nextCli
	return fetched, err
}

func backfillMailboxIMAPWithClient(
	ctx context.Context,
	cli *imapclient.Client,
	reconnect imapReconnectFunc,
	sess *profilemgr.Session,
	hooks PipelineHooks,
	accDTO accounts.EmailAccountDTO,
	mb backfillMailboxRow,
	limit int,
) (int, *imapclient.Client, error) {
	sel, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "SELECT "+mb.RemoteName, func() (*imap.SelectData, error) {
		return cli.Select(mb.RemoteName, &imap.SelectOptions{ReadOnly: true}).Wait()
	})
	if err != nil {
		return 0, cli, err
	}
	nowMs := time.Now().UnixMilli()
	if mb.UIDValidity > 0 && sel.UIDValidity > 0 && mb.UIDValidity != sel.UIDValidity {
		_, _ = sess.DB.Exec(`DELETE FROM messages_fts WHERE message_id IN (SELECT id FROM messages WHERE account_id=? AND remote_mailbox_id=?)`, mb.AccountID, mb.ID)
		_, _ = sess.DB.Exec(`DELETE FROM messages WHERE account_id=? AND remote_mailbox_id=?`, mb.AccountID, mb.ID)
		_, _ = sess.DB.Exec(`UPDATE remote_mailboxes SET uid_validity=?, last_uid=0, oldest_uid=0, history_exhausted=0, total_count=?, updated_at=? WHERE id=?`, sel.UIDValidity, sel.NumMessages, nowMs, mb.ID)
		mb.OldestUID, mb.LastUID = 0, 0
	} else {
		_, _ = sess.DB.Exec(`UPDATE remote_mailboxes SET total_count=?, updated_at=? WHERE id=?`, sel.NumMessages, nowMs, mb.ID)
	}
	if sel.NumMessages == 0 {
		_, _ = sess.DB.Exec(`UPDATE remote_mailboxes SET history_exhausted=1, updated_at=? WHERE id=?`, nowMs, mb.ID)
		return 0, cli, nil
	}

	oldestUID := resolveCurrentOldestUID(sess.DB, mb)
	if oldestUID == 1 {
		_, _ = sess.DB.Exec(`UPDATE remote_mailboxes SET oldest_uid=1, history_exhausted=1, updated_at=? WHERE id=?`, nowMs, mb.ID)
		return 0, cli, nil
	}
	candidates, err := queryOlderRemoteUIDs(ctx, cli, oldestUID, sel.NumMessages)
	if err != nil {
		return 0, cli, err
	}
	batchUIDs, exhausted := pickOlderUIDBatch(candidates, oldestUID, limit)
	if len(batchUIDs) == 0 {
		_, _ = sess.DB.Exec(`UPDATE remote_mailboxes SET oldest_uid=?, history_exhausted=1, updated_at=? WHERE id=?`, oldestUID, nowMs, mb.ID)
		return 0, cli, nil
	}

	fetchedTotal := 0
	committedOldest := oldestUID
	highestSeen := mb.LastUID
	disc := mailproto.DiscoveredMailbox{RemoteName: mb.RemoteName, LocalFolder: mb.LocalFolder}
	opts := syncMailboxOptions{Ctx: ctx, ProfileDir: sess.ProfileDir, Reconnect: reconnect}
	for _, chunk := range planMemoryBoundedBatches(ctx, cli, batchUIDs) {
		if err := ctx.Err(); err != nil {
			saveBackfillProgress(sess.DB, mb.ID, committedOldest, highestSeen, sel.NumMessages, false)
			return fetchedTotal, cli, err
		}
		bodySec := &imap.FetchItemBodySection{Peek: true}
		fetched, nextCli, failedInBatch, fErr := fetchBatchWithFallback(cli, sess.DB, accDTO, disc, chunk, bodySec, opts)
		cli = nextCli
		if len(fetched) == 0 && fErr != nil {
			saveBackfillProgress(sess.DB, mb.ID, committedOldest, highestSeen, sel.NumMessages, false)
			return fetchedTotal, cli, fErr
		}
		sort.Slice(fetched, func(i, j int) bool { return fetched[i].UID > fetched[j].UID })
		for i, fm := range fetched {
			raw := fm.FindBodySection(bodySec)
			if len(raw) == 0 {
				fetched[i] = nil
				continue
			}
			_, created, ingErr := IngestMessage(sess.DB, sess.Blobs, hooks, IngestInput{
				Source: IngestSourceBackfill, AccountID: accDTO.ID, AccountEmail: accDTO.Email,
				RemoteMailboxID: mb.ID, RemoteUID: uint32(fm.UID), Folder: mb.LocalFolder,
				IsUnread: !slices.Contains(fm.Flags, imap.FlagSeen), IsStarred: slices.Contains(fm.Flags, imap.FlagFlagged),
				ReceivedAt: fm.InternalDate, RawBytes: raw, SizeBytes: fm.RFC822Size,
			})
			fetched[i] = nil
			if ingErr == nil && created {
				fetchedTotal++
			}
		}
		if top := uint32(chunk[0]); top > highestSeen {
			highestSeen = top
		}
		// 单批即便存在极个别远端毒丸邮件拉取失败，单封已记录日志，仍推进游标避免死循环卡死。
		if failedInBatch < len(chunk) {
			if low := uint32(chunk[len(chunk)-1]); committedOldest == 0 || low < committedOldest {
				committedOldest = low
			}
		}
	}
	saveBackfillProgress(sess.DB, mb.ID, committedOldest, highestSeen, sel.NumMessages, exhausted)
	return fetchedTotal, cli, nil
}
