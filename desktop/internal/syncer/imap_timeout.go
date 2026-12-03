package syncer

import (
	"context"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
)

const (
	imapControlCmdTimeout = 25 * time.Second
	imapFlagsCmdTimeout   = 25 * time.Second
	imapFlushCmdTimeout   = 30 * time.Second
	imapLogoutTimeout     = 3 * time.Second
)

// runIMAPWithTimeout 为无原生 Context 的 IMAP 命令附加硬超时；超时或取消时主动关闭客户端打断半开连接阻塞。
func runIMAPWithTimeout[T any](
	ctx context.Context,
	cli *imapclient.Client,
	timeout time.Duration,
	stage string,
	fn func() (T, error),
) (T, error) {
	var zero T
	if err := imapContextErr(ctx); err != nil {
		closeIMAPQuietly(cli, true)
		return zero, err
	}
	if cli == nil {
		return zero, fmt.Errorf("%s: IMAP 客户端未连接", stage)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		timeout = imapControlCmdTimeout
	}
	type cmdRes struct {
		val T
		err error
	}
	ch := make(chan cmdRes, 1)
	go func() {
		v, err := fn()
		ch <- cmdRes{val: v, err: err}
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case res := <-ch:
		return res.val, res.err
	case <-ctx.Done():
		_ = cli.Close()
		return zero, ctx.Err()
	case <-timer.C:
		_ = cli.Close()
		return zero, fmt.Errorf("%s 超时(%s): %w", stage, timeout, context.DeadlineExceeded)
	}
}

func runIMAPActionWithTimeout(
	ctx context.Context,
	cli *imapclient.Client,
	timeout time.Duration,
	stage string,
	fn func() error,
) error {
	_, err := runIMAPWithTimeout(ctx, cli, timeout, stage, func() (struct{}, error) {
		return struct{}{}, fn()
	})
	return err
}
