package syncer

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/apperr"
)

func streamIMAPSection(ctx context.Context, cli *imapclient.Client, uid imap.UID, section *imap.FetchItemBodySection,
	timeout time.Duration, maxSize int64, consume func(io.Reader) error,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	defer context.AfterFunc(ctx, func() { _ = cli.Close() })()
	cmd := cli.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{UID: true, BodySection: []*imap.FetchItemBodySection{section}})
	var matched bool
	var consumeErr error
	for msg := cmd.Next(); msg != nil; msg = cmd.Next() {
		var gotUID imap.UID
		var gotBody bool
		for item := msg.Next(); item != nil; item = msg.Next() {
			switch v := item.(type) {
			case imapclient.FetchItemDataUID:
				gotUID = v.UID
			case imapclient.FetchItemDataBodySection:
				if v.Literal == nil || !v.MatchCommand(section) {
					continue
				}
				if gotBody || matched {
					consumeErr = errIMAPPartMismatch
					continue
				}
				gotBody = true
				if consumeErr == nil {
					var interrupted bool
					consumeErr, interrupted = consumeIMAPLiteral(v.Literal, maxSize, consume)
					if interrupted {
						// 读取错误后解码协程已接管连接，Next 会再次尝试消耗同一个 literal。
						_ = cli.Close()
						return consumeErr
					}
				}
			}
		}
		if gotBody {
			if gotUID != uid {
				consumeErr = errIMAPPartMismatch
			}
			matched = true
		}
	}
	err := cmd.Close()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	if !matched {
		return errIMAPPartMismatch
	}
	return consumeErr
}

func consumeIMAPLiteral(literal imap.LiteralReader, maxSize int64, consume func(io.Reader) error) (error, bool) {
	size := literal.Size()
	if size <= 0 {
		return errIMAPPartMismatch, false
	}
	if size > maxSize {
		return apperr.New(apperr.CodeInvalidInput, "附件分段超过下载大小上限"), false
	}
	checked := &checkedIMAPLiteral{LimitedReader: io.LimitedReader{R: literal, N: size}}
	err := consume(checked)
	if err == nil {
		_, err = io.Copy(io.Discard, checked)
	}
	if checked.err != nil {
		return checked.err, true
	}
	return err, false
}

type checkedIMAPLiteral struct {
	io.LimitedReader
	err error
}

func (r *checkedIMAPLiteral) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	n, err := r.LimitedReader.Read(p)
	if err != nil && r.N > 0 {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		r.err = err
	}
	return n, err
}
