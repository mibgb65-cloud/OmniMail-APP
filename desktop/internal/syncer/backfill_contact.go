package syncer

import (
	"context"
	"slices"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

const maxContactBackfillPerBox = 200

// ContactBackfillResult 描述按联系人定向回溯远端历史往来邮件的结果。
type ContactBackfillResult struct {
	FetchedCount   int `json:"fetchedCount"`
	ScannedBoxes   int `json:"scannedBoxes"`
	RemainingBoxes int `json:"remainingBoxes"`
}

func (m *Manager) BackfillContactHistory(ctx context.Context, peerEmails, accountIDs []string) (ContactBackfillResult, error) {
	emails := normalizeContactBackfillEmails(peerEmails)
	if len(emails) == 0 {
		return ContactBackfillResult{}, apperr.New(apperr.CodeInvalidInput, "缺少有效的联系人邮箱地址")
	}
	m.mu.Lock()
	sess, tm, hooks := m.sess, m.tm, m.hooks
	m.mu.Unlock()
	if sess == nil {
		return ContactBackfillResult{}, apperr.New(apperr.CodeInternal, "当前工作空间尚未就绪")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	mailboxes, err := listContactBackfillMailboxes(sess.DB, accountIDs)
	if err != nil {
		return ContactBackfillResult{}, err
	}
	var res ContactBackfillResult
	var firstErr error
	for accID, boxes := range groupMailboxesByAccount(mailboxes) {
		if runCtx.Err() != nil {
			firstErr = runCtx.Err()
			break
		}
		var n, scanned int
		var aErr error
		if len(boxes) > 0 && boxes[0].RemoteID != "" {
			n, scanned, aErr = backfillContactAccountJMAP(runCtx, sess, hooks, accID, boxes, emails)
		} else {
			download := newIMAPDownload(m.bus, accID, "contact")
			n, scanned, aErr = backfillContactAccountIMAP(runCtx, sess, tm, hooks, accID, boxes, emails, download)
			download.close()
		}
		res.FetchedCount += n
		res.ScannedBoxes += scanned
		if aErr != nil && firstErr == nil {
			firstErr = aErr
		}
	}
	res.RemainingBoxes = countIncompleteChatMailboxes(sess.DB, accountIDs)
	if res.FetchedCount > 0 {
		if m.bus != nil {
			counts, _ := search.GetFolderCounts(sess.DB, "")
			m.bus.Emit(events.MailDelta, events.MailDeltaPayload{FolderCounts: counts.Counts})
		}
		m.notifyTrayUnread()
		return res, nil
	}
	return res, firstErr
}

func backfillContactAccountIMAP(
	ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, hooks PipelineHooks,
	accountID string, boxes []backfillMailboxRow, emails []string, download *imapDownload,
) (int, int, error) {
	epCfg, accDTO, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, accountID)
	if err != nil {
		return 0, 0, err
	}
	cli, err := mailproto.ConnectIMAP(ctx, epCfg, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { closeIMAPQuietly(cli, false) }()
	reconnect := func() (*imapclient.Client, error) { return mailproto.ConnectIMAP(ctx, epCfg, nil) }
	fetchedTotal, scanned := 0, 0
	var firstErr error
	for _, mb := range boxes {
		if ctx.Err() != nil {
			break
		}
		sel, sErr := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "SELECT "+mb.RemoteName, func() (*imap.SelectData, error) {
			return cli.Select(mb.RemoteName, &imap.SelectOptions{ReadOnly: true}).Wait()
		})
		if sErr != nil {
			if firstErr == nil {
				firstErr = sErr
			}
			continue
		}
		scanned++
		if sel.NumMessages == 0 {
			continue
		}
		uids, qErr := searchContactUIDsIMAP(ctx, cli, emails)
		if qErr != nil {
			if firstErr == nil {
				firstErr = qErr
			}
			continue
		}
		missing := filterMissingLocalUIDs(sess.DB, mb.ID, uids, maxContactBackfillPerBox)
		if len(missing) == 0 {
			continue
		}
		disc := mailproto.DiscoveredMailbox{RemoteName: mb.RemoteName, LocalFolder: mb.LocalFolder}
		if sel.UIDValidity != mb.UIDValidity {
			return fetchedTotal, scanned, errBackfillMailboxChanged
		}
		opts := syncMailboxOptions{Ctx: ctx, download: download, ProfileDir: sess.ProfileDir, Reconnect: reconnect, ExpectedUIDValidity: &mb.UIDValidity}
		chunks, active, err := planMemoryBoundedBatches(cli, disc, &opts, missing)
		cli = active
		if err != nil {
			return fetchedTotal, scanned, err
		}
		for _, chunk := range chunks {
			fetched, nextCli, fErr := fetchMailboxBodies(cli, sess.DB, accDTO, disc, chunk, opts)
			cli = nextCli
			if fErr != nil && firstErr == nil {
				firstErr = fErr
			}
			for i, fm := range fetched {
				fetched[i] = imapBody{}
				if slices.Contains(fm.Flags, imap.FlagDeleted) {
					continue
				}
				// 定向补齐只幂等入库，不推进 oldest_uid，防止全量回填跳过中间邮件。
				_, created, ingErr := IngestMessage(sess.DB, sess.Blobs, hooks, IngestInput{
					Source: IngestSourceBackfill, AccountID: accDTO.ID, AccountEmail: accDTO.Email, profileDir: sess.ProfileDir,
					RemoteMailboxID: mb.ID, RemoteUID: uint32(fm.UID), Folder: mb.LocalFolder,
					IsUnread: !slices.Contains(fm.Flags, imap.FlagSeen), IsStarred: slices.Contains(fm.Flags, imap.FlagFlagged),
					ReceivedAt: fm.InternalDate, RawBytes: fm.raw, Parsed: fm.parsed, SizeBytes: fm.RFC822Size, expectedUIDValidity: &mb.UIDValidity,
				})
				if ingErr == nil && created {
					fetchedTotal++
				}
			}
			if cli == nil {
				return fetchedTotal, scanned, firstErr
			}
		}
	}
	return fetchedTotal, scanned, firstErr
}

func backfillContactAccountJMAP(
	ctx context.Context, sess *profilemgr.Session, hooks PipelineHooks,
	accountID string, boxes []backfillMailboxRow, emails []string,
) (int, int, error) {
	acc, err := accounts.GetByID(sess.DB, sess.Vault, accountID)
	if err != nil {
		return 0, 0, err
	}
	cli, err := accounts.OpenJMAP(ctx, sess.DB, sess.Vault, acc)
	if err != nil {
		return 0, 0, err
	}
	defer cli.Close()
	mbs, err := cli.DiscoverMailboxes(ctx)
	if err != nil {
		return 0, 0, err
	}
	s := jmapSync{ctx: ctx, w: &SyncWorker{sess: sess, hooks: hooks}, acc: acc, cli: cli, boxes: make(map[string]jmap.Mailbox)}
	for _, b := range mbs.List {
		s.boxes[b.ID] = b
	}
	for _, em := range emails {
		for _, field := range []string{"from", "to", "cc"} {
			page, err := cli.QueryAndGetEmails(ctx, map[string]any{field: em}, jmapRecentFirst, 0, jmapPageSize)
			if err == nil {
				for _, mail := range page.List {
					_ = s.ingest(mail, IngestSourceBackfill)
				}
			}
		}
	}
	return len(s.delta.AddedIDs), len(boxes), nil
}
