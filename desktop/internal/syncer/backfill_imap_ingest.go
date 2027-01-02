package syncer

import (
	"errors"
	"fmt"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func ingestIMAPHistoryChunk(cli *imapclient.Client, sess *profilemgr.Session, hooks PipelineHooks,
	acc accounts.EmailAccountDTO, mb backfillMailboxRow, disc mailproto.DiscoveredMailbox,
	opts syncMailboxOptions, chunk []imap.UID) (backfillStep, uint32, *imapclient.Client, error) {
	skipped := make(map[imap.UID]bool)
	targets, err := historyFetchTargets(opts.Ctx, sess.DB, mb, chunk, skipped)
	if err != nil {
		return backfillStep{}, 0, cli, err
	}
	isolated := make(map[imap.UID]bool)
	opts.OnIsolatedBody = func(uid imap.UID) { isolated[uid] = true }
	opts.OnMissingUID = func(uid imap.UID) { skipped[uid] = true }
	msgs, cli, fetchErr := fetchMailboxBodies(cli, sess.DB, acc, disc, targets, opts)
	step, oldest, err := storeHistoryBodies(sess, hooks, acc, mb, opts, chunk, msgs, skipped, isolated, fetchErr)
	return step, oldest, cli, err
}

func storeHistoryBodies(sess *profilemgr.Session, hooks PipelineHooks, acc accounts.EmailAccountDTO, mb backfillMailboxRow,
	opts syncMailboxOptions, chunk []imap.UID, msgs []imapBody,
	skipped, isolated map[imap.UID]bool, fetchErr error) (backfillStep, uint32, error) {
	byUID := make(map[imap.UID]*imapBody, len(msgs))
	for i := range msgs {
		byUID[msgs[i].UID] = &msgs[i]
	}
	var step backfillStep
	var oldest uint32
	for _, uid := range chunk {
		msg := byUID[uid]
		if isolated[uid] && fetchErr == nil {
			queued, err := recordBodyFailure(sess.DB, opts, mb.ID, uid, 1)
			if err != nil {
				return step, oldest, err
			}
			if !queued {
				return step, oldest, fmt.Errorf("历史 UID=%d 等待重试", uid)
			}
			logPendingBody(sess.DB, opts, acc.ID, uid)
			step.queued = true
			skipped[uid] = true
		}
		if (msg == nil && skipped[uid]) || (msg != nil && slices.Contains(msg.Flags, imap.FlagDeleted)) {
			oldest = uint32(uid)
			continue
		}
		if msg == nil {
			return step, oldest, errors.Join(fmt.Errorf("历史 UID=%d 未返回完整正文", uid), fetchErr)
		}
		// 只提交降序的连续已确认前缀；连接故障时后半段可能根本没有发出请求。
		id, _, err := IngestMessage(sess.DB, sess.Blobs, hooks, IngestInput{
			Source: IngestSourceBackfill, AccountID: acc.ID, AccountEmail: acc.Email, profileDir: sess.ProfileDir,
			RemoteMailboxID: mb.ID, RemoteUID: uint32(uid), Folder: mb.LocalFolder,
			IsUnread: !slices.Contains(msg.Flags, imap.FlagSeen), IsStarred: slices.Contains(msg.Flags, imap.FlagFlagged),
			ReceivedAt: msg.InternalDate, RawBytes: msg.raw, Parsed: msg.parsed, SizeBytes: msg.RFC822Size,
			expectedUIDValidity: &mb.UIDValidity,
			onCreated: func(folder string) {
				step.created++
				step.addFolder(mb.LocalFolder)
				step.addFolder(folder)
			},
		})
		if err != nil {
			return step, oldest, fmt.Errorf("历史 UID=%d 入库失败: %w", uid, err)
		}
		if id == "" {
			return step, oldest, fmt.Errorf("历史 UID=%d 没有可提交的邮件", uid)
		}
		oldest = uint32(uid)
	}
	return step, oldest, fetchErr
}
