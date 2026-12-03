package syncer

import (
	"errors"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func verifyIMAPUIDs(cli *imapclient.Client, opts syncMailboxOptions, uids []imap.UID) (imap.UIDSet, error) {
	var scope imap.UIDSet
	scope.AddRange(slices.Min(uids), slices.Max(uids))
	data, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "核实分片 UID", func() (*imap.SearchData, error) {
		return cli.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{scope}}, nil).Wait()
	})
	if imapUIDRangeRejected(err) {
		ids, err := fetchHistoryUIDs(cli, opts, scope)
		var found imap.UIDSet
		found.AddNum(ids...)
		return found, err
	}
	if err != nil {
		return nil, err
	}
	if data != nil {
		if found, ok := data.All.(imap.UIDSet); ok && !found.Dynamic() {
			return found, nil
		}
	}
	return nil, errors.New("IMAP 未返回可核实的 UID 集合")
}

func imapUIDRangeRejected(err error) bool {
	var status *imap.Error
	if !errors.As(err, &status) || !imapRejectedCommand(err) {
		return false
	}
	switch status.Code {
	case "", imap.ResponseCodeClientBug, imap.ResponseCodeCannot:
		return true
	default:
		return false
	}
}
