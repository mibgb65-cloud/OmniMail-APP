package syncer

import (
	"context"
	"errors"
	"fmt"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func (opts syncMailboxOptions) reconnectMailbox(cli *imapclient.Client, name string) (*imapclient.Client, *imap.SelectData, error) {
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

func imapContextErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

func imapCancellation(ctx context.Context, err error) error {
	if ctxErr := imapContextErr(ctx); ctxErr != nil {
		return ctxErr
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	return nil
}

func dialIMAPIfActive(ctx context.Context, dial imapReconnectFunc) (*imapclient.Client, error) {
	if err := imapContextErr(ctx); err != nil {
		return nil, err
	}
	if dial == nil {
		return nil, errors.New("未配置 IMAP 重连回调")
	}
	return dial()
}

func reconnectError(opts syncMailboxOptions, stage string, err error) error {
	if ctxErr := imapContextErr(opts.Ctx); ctxErr != nil {
		return ctxErr
	}
	return fmt.Errorf("%s失败且重连失败: %w", stage, err)
}
