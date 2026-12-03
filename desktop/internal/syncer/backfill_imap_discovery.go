package syncer

import (
	"errors"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/mailproto"
)

func queryOlderRemoteUIDs(cli *imapclient.Client, mb mailproto.DiscoveredMailbox, opts syncMailboxOptions,
	sel *imap.SelectData, oldest uint32, limit int) ([]imap.UID, *imapclient.Client, error) {
	recoverConnection := func(err error) error {
		if !isConnectionLevelError(err) {
			return opts.Ctx.Err()
		}
		next, selected, reconnectErr := opts.reconnectMailbox(cli, mb.RemoteName)
		cli = next
		if reconnectErr == nil {
			*sel = *selected
		}
		return reconnectErr
	}
	if oldest > 1 {
		var first imap.SeqSet
		first.AddNum(1)
		uids, err := fetchHistoryUIDs(cli, opts, first)
		if isConnectionLevelError(err) {
			err = recoverConnection(err)
			if err == nil && sel.NumMessages > 0 {
				uids, err = fetchHistoryUIDs(cli, opts, first)
			}
		}
		if err != nil {
			return nil, cli, err
		}
		if sel.NumMessages == 0 {
			return nil, cli, nil
		}
		if len(uids) == 0 {
			return nil, cli, errors.New("历史邮箱未返回第一封邮件的 UID，请重新选择邮箱")
		}
		// QQ 拒绝完全位于可见 UID 范围之前的区间，但接受第一封的序号。
		if oldest <= uint32(uids[0]) {
			return nil, cli, nil
		}
	}
	criteria := &imap.SearchCriteria{}
	var uidRange imap.UIDSet
	if oldest > 1 {
		uidRange.AddRange(1, imap.UID(oldest-1))
		criteria.UID = []imap.UIDSet{uidRange}
	}
	result, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "历史 UID SEARCH", func() (*imap.SearchData, error) {
		return cli.UIDSearch(criteria, nil).Wait()
	})
	if err == nil && result != nil {
		return result.AllUIDs(), cli, nil
	}
	if err != nil && !isConnectionLevelError(err) && !imapRejectedCommand(err) {
		return nil, cli, err
	}
	if recoverErr := recoverConnection(err); recoverErr != nil {
		return nil, cli, recoverErr
	}
	if oldest > 1 && sel.NumMessages > 0 {
		uids, err := fetchHistoryUIDs(cli, opts, uidRange)
		if err == nil {
			return uids, cli, nil
		}
		if recoverErr := recoverConnection(err); recoverErr != nil {
			return nil, cli, recoverErr
		}
		if !imapRejectedCommand(err) && !isConnectionLevelError(err) {
			return nil, cli, err
		}
	}
	uids, err := historyUIDsBySequence(cli, opts, sel.NumMessages, oldest, limit)
	return uids, cli, err
}

func historyUIDsBySequence(cli *imapclient.Client, opts syncMailboxOptions, total, oldest uint32, limit int) ([]imap.UID, error) {
	// 序号越大对应越新的 UID；保留 limit+1 作为是否还有后续历史的证据。
	var uids []imap.UID
	for end := total; end > 0; {
		start := end - min(end-1, 499)
		var seq imap.SeqSet
		seq.AddRange(start, end)
		found, err := fetchHistoryUIDs(cli, opts, seq)
		if err != nil {
			return nil, err
		}
		if uint32(len(found)) != end-start+1 {
			return nil, errors.New("历史邮箱序号范围不完整，请重新选择邮箱")
		}
		for _, uid := range found {
			if oldest == 0 || uint32(uid) < oldest {
				uids = append(uids, uid)
			}
		}
		if len(uids) > limit {
			break
		}
		end = start - 1
	}
	return uids, nil
}

func fetchHistoryUIDs(cli *imapclient.Client, opts syncMailboxOptions, set imap.NumSet) ([]imap.UID, error) {
	msgs, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "历史 FETCH UID", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(set, &imap.FetchOptions{UID: true}).Collect()
	})
	if err != nil {
		return nil, err
	}
	var uids []imap.UID
	for _, msg := range msgs {
		if msg.UID > 0 {
			uids = append(uids, msg.UID)
		}
	}
	return uids, nil
}

func imapRejectedCommand(err error) bool {
	var status *imap.Error
	return errors.As(err, &status) && (status.Type == imap.StatusResponseTypeBad || status.Type == imap.StatusResponseTypeNo)
}

func verifyHistoryUIDGone(cli *imapclient.Client, opts syncMailboxOptions, uid imap.UID) (bool, error) {
	data, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "核实历史 UID", func() (*imap.SearchData, error) {
		return cli.UIDSearch(&imap.SearchCriteria{}, nil).Wait()
	})
	if err != nil {
		return false, err
	}
	if data != nil {
		if set, ok := data.All.(imap.UIDSet); ok {
			return !set.Contains(uid), nil
		}
	}
	return false, nil
}
