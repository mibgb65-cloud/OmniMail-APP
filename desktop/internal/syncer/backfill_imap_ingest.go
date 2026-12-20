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
	opts.OnMissingUID = func(uid imap.UID) { skipped[uid] = true }
	body := &imap.FetchItemBodySection{Peek: true}
	msgs, cli, fetchErr := fetchBatchWithFallback(cli, sess.DB, acc, disc, chunk, body, opts)
	byUID := make(map[imap.UID]*imapclient.FetchMessageBuffer, len(msgs))
	for _, msg := range msgs {
		if len(msg.FindBodySection(body)) > 0 {
			byUID[msg.UID] = msg
		}
	}
	var step backfillStep
	var oldest uint32
	for _, uid := range chunk {
		msg := byUID[uid]
		if (msg == nil && skipped[uid]) || (msg != nil && slices.Contains(msg.Flags, imap.FlagDeleted)) {
			oldest = uint32(uid)
			continue
		}
		if msg == nil || len(msg.FindBodySection(body)) == 0 {
			return step, oldest, cli, errors.Join(fmt.Errorf("历史 UID=%d 未返回完整正文", uid), fetchErr)
		}
		// 只提交降序的连续已确认前缀；连接故障时后半段可能根本没有发出请求。
		raw := msg.FindBodySection(body)
		id, _, err := IngestMessage(sess.DB, sess.Blobs, hooks, IngestInput{
			Source: IngestSourceBackfill, AccountID: acc.ID, AccountEmail: acc.Email,
			RemoteMailboxID: mb.ID, RemoteUID: uint32(uid), Folder: mb.LocalFolder,
			IsUnread: !slices.Contains(msg.Flags, imap.FlagSeen), IsStarred: slices.Contains(msg.Flags, imap.FlagFlagged),
			ReceivedAt: msg.InternalDate, RawBytes: raw, SizeBytes: msg.RFC822Size,
			expectedUIDValidity: &mb.UIDValidity,
			onCreated: func(folder string) {
				step.created++
				step.addFolder(mb.LocalFolder)
				step.addFolder(folder)
			},
		})
		if err != nil {
			return step, oldest, cli, fmt.Errorf("历史 UID=%d 入库失败: %w", uid, err)
		}
		if id == "" {
			return step, oldest, cli, fmt.Errorf("历史 UID=%d 没有可提交的邮件", uid)
		}
		oldest = uint32(uid)
	}
	return step, oldest, cli, fetchErr
}
