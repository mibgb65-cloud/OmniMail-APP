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

type imapBodyIssue struct {
	err       error
	mayBeGone bool
	isolation bool
	needsPeer bool
}

var errIMAPEmptyBody = errors.New("单封重取未返回正文")

func fetchIndividually(
	cli *imapclient.Client, db *sql.DB, acc accounts.EmailAccountDTO, mb mailproto.DiscoveredMailbox,
	uids []imap.UID, body *imap.FetchItemBodySection, opts syncMailboxOptions,
	out []*imapclient.FetchMessageBuffer, batchErr error,
) ([]*imapclient.FetchMessageBuffer, *imapclient.Client, error) {
	if err := imapContextErr(opts.Ctx); err != nil {
		return out, cli, err
	}
	if batchErr != nil {
		AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "warn", "folder-sync", 0,
			fmt.Sprintf("文件夹 %s 批量拉取失败，降级为逐封拉取（%d 封）", mb.RemoteName, len(uids)), batchErr.Error())
		if opts.Reconnect != nil && (isConnectionLevelError(batchErr) || len(uids) > 1) {
			next, _, err := opts.reconnectMailbox(cli, mb.RemoteName)
			if err != nil {
				return out, nil, reconnectError(opts, "批次拉取", err)
			}
			cli = next
		} else if isConnectionLevelError(batchErr) {
			return out, cli, batchErr
		}
	}
	missing := missingIMAPBodies(uids, out, body)
	issues := make(map[imap.UID]imapBodyIssue)
	var selection *imap.SelectData
	for _, uid := range missing {
		if err := imapContextErr(opts.Ctx); err != nil {
			return out, cli, err
		}
		t0 := time.Now()
		single, err := fetchMessagesWithTimeout(opts.Ctx, cli, []imap.UID{uid}, body, opts.bodyFetchTimeout())
		if cancelErr := imapCancellation(opts.Ctx, err); cancelErr != nil {
			return append(out, single...), cli, cancelErr
		}
		if err == nil && len(missingIMAPBodies([]imap.UID{uid}, single, body)) == 0 {
			out = append(out, single...)
			continue
		}
		if err == nil {
			issues[uid] = imapBodyIssue{err: errIMAPEmptyBody, mayBeGone: true, isolation: true}
			continue
		}
		AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "error", "message-fetch", time.Since(t0).Milliseconds(),
			fmt.Sprintf("文件夹 %s 单封邮件 UID=%d 拉取失败", mb.RemoteName, uid), err.Error())
		if isConnectionLevelError(err) {
			if opts.Reconnect == nil {
				return out, cli, uidBodyError(uid, err)
			}
			next, selected, reconnectErr := opts.reconnectMailbox(cli, mb.RemoteName)
			if reconnectErr != nil {
				return out, nil, reconnectError(opts, "单封降级", reconnectErr)
			}
			cli, selection = next, selected
			if opts.OnMissingUID == nil {
				return out, cli, uidBodyError(uid, err)
			}
		}
		issues[uid] = classifyIMAPBodyIssue(err)
	}
	if opts.OnMissingUID == nil {
		return out, cli, firstIMAPBodyError(missing, issues)
	}
	cli, err := resolveIMAPBodyFailures(cli, mb, opts, uids, issues, out, body, selection)
	return out, cli, err
}

func hasIMAPBodyPeer(bodies []*imapclient.FetchMessageBuffer, body *imap.FetchItemBodySection) bool {
	for _, msg := range bodies {
		if len(msg.FindBodySection(body)) != 0 {
			return true
		}
	}
	return false
}

func uidBodyError(uid imap.UID, err error) error {
	return fmt.Errorf("UID=%d 拉取失败: %w", uid, err)
}

func firstIMAPBodyError(ordered []imap.UID, issues map[imap.UID]imapBodyIssue) error {
	for _, uid := range ordered {
		if issue, ok := issues[uid]; ok {
			return uidBodyError(uid, issue.err)
		}
	}
	return nil
}

func missingIMAPBodies(uids []imap.UID, msgs []*imapclient.FetchMessageBuffer, body *imap.FetchItemBodySection) []imap.UID {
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
