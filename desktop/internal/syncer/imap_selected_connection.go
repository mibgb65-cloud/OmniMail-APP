package syncer

import (
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func (opts syncMailboxOptions) reconnectMailbox(cli *imapclient.Client, name string) (*imapclient.Client, *imap.SelectData, error) {
	if opts.Ctx != nil && opts.Ctx.Err() != nil {
		closeIMAPQuietly(cli, true)
		return nil, nil, opts.Ctx.Err()
	}
	next, sel, err := reconnectAndSelectMailbox(opts.Ctx, cli, opts.Reconnect, name)
	if err != nil {
		return nil, nil, err
	}
	if opts.ExpectedUIDValidity != nil && sel.UIDValidity != *opts.ExpectedUIDValidity {
		closeIMAPQuietly(next, true)
		return nil, nil, errBackfillMailboxChanged
	}
	return next, sel, nil
}
