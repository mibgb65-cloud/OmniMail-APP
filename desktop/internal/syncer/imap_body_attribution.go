package syncer

import (
	"errors"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/mailproto"
)

func classifyIMAPBodyIssue(err error) imapBodyIssue {
	issue := imapBodyIssue{err: err}
	if isConnectionLevelError(err) {
		issue.mayBeGone, issue.needsPeer = true, true
		return issue
	}
	var status *imap.Error
	if errors.As(err, &status) && imapRejectedCommand(err) {
		switch status.Code {
		case imap.ResponseCodeNonExistent:
			issue.mayBeGone = true
		case imap.ResponseCodeCorruption, imap.ResponseCodeParse, imap.ResponseCodeUnknownCTE:
			issue.mayBeGone, issue.isolation = true, true
		case "":
			issue.mayBeGone, issue.needsPeer = true, true
		}
	}
	return issue
}

func resolveIMAPBodyFailures(cli *imapclient.Client, mb mailproto.DiscoveredMailbox, opts syncMailboxOptions, ordered []imap.UID,
	issues map[imap.UID]imapBodyIssue, bodies []*imapclient.FetchMessageBuffer, body *imap.FetchItemBodySection,
	selection *imap.SelectData) (*imapclient.Client, error) {
	var uids []imap.UID
	for _, uid := range ordered {
		if issues[uid].mayBeGone {
			uids = append(uids, uid)
		}
	}
	if len(uids) == 0 {
		return cli, firstIMAPBodyError(ordered, issues)
	}
	// 通用拒绝或连接错误必须同时有同轮的对照正文和重新 SELECT 的会话证据。
	peerOK := hasIMAPBodyPeer(bodies, body)
	present, err := verifyIMAPUIDs(cli, opts, uids)
	if err != nil {
		if isConnectionLevelError(err) || imapCancellation(opts.Ctx, err) != nil {
			closeIMAPQuietly(cli, true)
			cli = nil
		}
		return cli, errors.Join(firstIMAPBodyError(ordered, issues), err)
	}
	if err := imapContextErr(opts.Ctx); err != nil {
		return cli, err
	}
	for _, uid := range uids {
		if !present.Contains(uid) {
			opts.OnMissingUID(uid)
			delete(issues, uid)
		}
	}
	if opts.OnIsolatedBody == nil {
		return cli, firstIMAPBodyError(ordered, issues)
	}
	var ambiguous imap.UID
	for _, uid := range uids {
		if issues[uid].needsPeer {
			ambiguous = uid
			break
		}
	}
	// 多封逐封请求全部失败时不探测、不归因；单 UID 分片可以用箱内另一封作对照。
	if ambiguous != 0 && (peerOK || len(ordered) == 1) && opts.Reconnect != nil {
		if selection == nil {
			cli, selection, err = opts.reconnectMailbox(cli, mb.RemoteName)
			if err != nil {
				return nil, reconnectError(opts, "核实正文故障", err)
			}
		}
		if !peerOK && selection.NumMessages > 1 {
			peerOK, err = probeIMAPBodyPeer(cli, opts, ambiguous, body)
			if err != nil {
				closeIMAPQuietly(cli, true)
				return nil, err
			}
		}
	}
	for _, uid := range ordered {
		issue := issues[uid]
		if issue.err != nil && !issue.isolation && !(issue.needsPeer && selection != nil && peerOK) {
			return cli, firstIMAPBodyError(ordered, issues)
		}
	}
	for _, uid := range ordered {
		if issues[uid].err != nil {
			opts.OnIsolatedBody(uid)
		}
	}
	return cli, nil
}

func probeIMAPBodyPeer(cli *imapclient.Client, opts syncMailboxOptions, failed imap.UID,
	body *imap.FetchItemBodySection) (bool, error) {
	var seq imap.SeqSet
	seq.AddRange(1, 2)
	uids, err := fetchHistoryUIDs(cli, opts, seq)
	if err != nil {
		return false, err
	}
	for _, uid := range uids {
		if uid == failed {
			continue
		}
		probe := *body
		probe.Partial = &imap.SectionPartial{Size: 8192}
		msgs, _, err := fetchSections(opts.Ctx, cli, []imap.UID{uid}, []*imap.FetchItemBodySection{&probe}, opts.sizes[uid], imapControlCmdTimeout, nil)
		if err != nil {
			return false, err
		}
		return len(missingIMAPBodies([]imap.UID{uid}, msgs, &probe)) == 0, nil
	}
	return false, nil
}
