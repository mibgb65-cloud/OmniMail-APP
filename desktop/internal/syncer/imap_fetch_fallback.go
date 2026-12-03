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
	issues := make(map[imap.UID]error)
	for _, uid := range missing {
		if err := imapContextErr(opts.Ctx); err != nil {
			return out, cli, err
		}
		t0 := time.Now()
		single, err := fetchMessagesWithTimeout(opts.Ctx, cli, []imap.UID{uid}, body, singleFetchTimeout)
		if cancelErr := imapContextErr(opts.Ctx); cancelErr != nil {
			return append(out, single...), cli, cancelErr
		}
		if err == nil {
			out = append(out, single...)
			if len(missingIMAPBodies([]imap.UID{uid}, single, body)) != 0 {
				issues[uid] = errIMAPEmptyBody
			}
			continue
		}
		if isConnectionLevelError(err) {
			// 只记录已确认的单封失败；断连和未尝试 UID 不得计入跳过预算。
			if opts.OnBodyFailure != nil {
				// 下一轮普通同步重新建立连接；不在此连接上继续核实或推进未确认的 UID。
				closeIMAPQuietly(cli, true)
				return out, nil, fmt.Errorf("UID=%d 拉取失败: %w", uid, err)
			}
			if opts.Reconnect != nil {
				next, _, reconnectErr := opts.reconnectMailbox(cli, mb.RemoteName)
				if reconnectErr != nil {
					return out, nil, reconnectError(opts, "单封降级", reconnectErr)
				}
				cli = next
			}
			return out, cli, fmt.Errorf("UID=%d 拉取失败: %w", uid, err)
		}
		AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "error", "message-fetch", time.Since(t0).Milliseconds(),
			fmt.Sprintf("文件夹 %s 单封邮件 UID=%d 拉取失败", mb.RemoteName, uid), err.Error())
		if opts.OnMissingUID != nil && confirmedMissingIMAPUID(err, opts.OnBodyFailure == nil) {
			opts.OnMissingUID(uid)
		} else {
			issues[uid] = err
		}
	}
	if opts.OnMissingUID == nil {
		return out, cli, firstIMAPBodyError(missing, issues)
	}
	return out, cli, resolveIMAPBodyFailures(cli, opts, missing, issues)
}

var errIMAPEmptyBody = errors.New("单封重取未返回正文")

func resolveIMAPBodyFailures(cli *imapclient.Client, opts syncMailboxOptions,
	ordered []imap.UID, issues map[imap.UID]error) error {
	if len(issues) == 0 {
		return nil
	}
	uids := make([]imap.UID, 0, len(issues))
	for _, uid := range ordered {
		if issues[uid] != nil {
			uids = append(uids, uid)
		}
	}
	present, err := verifyIMAPUIDs(cli, opts, uids)
	if err != nil {
		return errors.Join(firstIMAPBodyError(ordered, issues), err)
	}
	for _, uid := range uids {
		if !present.Contains(uid) || (opts.OnBodyFailure != nil && opts.OnBodyFailure(uid, issues[uid])) {
			opts.OnMissingUID(uid)
			delete(issues, uid)
		}
	}
	return firstIMAPBodyError(ordered, issues)
}

func firstIMAPBodyError(ordered []imap.UID, issues map[imap.UID]error) error {
	for _, uid := range ordered {
		if err := issues[uid]; err != nil {
			return fmt.Errorf("UID=%d 拉取失败: %w", uid, err)
		}
	}
	return nil
}

func confirmedMissingIMAPUID(err error, allowCorruption bool) bool {
	var status *imap.Error
	return errors.As(err, &status) && (status.Code == imap.ResponseCodeNonExistent ||
		(allowCorruption && status.Code == imap.ResponseCodeCorruption))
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
