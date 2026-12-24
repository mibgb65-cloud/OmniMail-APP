package syncer

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const (
	minFetchTimeout = 45 * time.Second
	maxFetchTimeout = 3 * time.Minute
	lazyMessageSize = 10 << 20
)

// 预留命令响应时间，再按 256 KiB/s 估算传输耗时。未知大小仍使用基础时限。
func downloadTimeout(size int64) time.Duration {
	seconds := min(max(size, 0)/(256<<10), int64(maxFetchTimeout/time.Second))
	return min(minFetchTimeout+time.Duration(seconds)*time.Second, maxFetchTimeout)
}

func (opts syncMailboxOptions) fetchSize(uids []imap.UID) int64 {
	var size int64
	for _, uid := range uids {
		size += opts.sizes[uid]
	}
	return size
}

func (opts syncMailboxOptions) bodyFetchTimeout(uids []imap.UID) time.Duration {
	if len(uids) == 1 && opts.singleBodyTimeout > 0 {
		return opts.singleBodyTimeout
	}
	return downloadTimeout(opts.fetchSize(uids))
}

type transferMetrics struct {
	expected, received int64
	duration           time.Duration
}

func (m transferMetrics) String() string {
	size := "未知"
	if m.expected > 0 {
		size = fmt.Sprintf("%d B", m.expected)
	}
	return fmt.Sprintf("邮件总大小=%s，已接收=%d B，耗时=%d ms", size, m.received, m.duration.Milliseconds())
}

type byteCounter struct{ n atomic.Int64 }

func (c *byteCounter) Write(p []byte) (int, error) {
	c.n.Add(int64(len(p)))
	return len(p), nil
}

func fetchSections(ctx context.Context, cli *imapclient.Client, uids []imap.UID, sections []*imap.FetchItemBodySection,
	size int64, timeout time.Duration, batch *downloadBatch) ([]*imapclient.FetchMessageBuffer, transferMetrics, error) {
	start := time.Now()
	var progress byteCounter
	var sink io.Writer = &progress
	if batch != nil {
		sink = io.MultiWriter(sink, &batch.received)
	}
	set := buildCompactUIDSet(uids)
	msgs, err := runIMAPWithTimeout(ctx, cli, timeout, "拉取邮件", func() ([]*imapclient.FetchMessageBuffer, error) {
		cmd := cli.Fetch(set, &imap.FetchOptions{UID: true, Flags: true, InternalDate: true, RFC822Size: true, BodySection: sections})
		var out []*imapclient.FetchMessageBuffer
		for data := cmd.Next(); data != nil; data = cmd.Next() {
			msg, err := readIMAPBody(data, sink)
			if err != nil {
				_ = cmd.Close()
				return out, err
			}
			if set.Contains(msg.UID) {
				out = append(out, msg)
				if batch != nil && len(sections) == 1 && len(msg.FindBodySection(sections[0])) > 0 {
					batch.complete(msg.UID)
				}
			}
		}
		return out, cmd.Close()
	})
	metrics := transferMetrics{size, progress.n.Load(), time.Since(start)}
	if err != nil {
		err = fmt.Errorf("%w（%s）", err, metrics)
	}
	return msgs, metrics, err
}

// 只交付读完所有字节的邮件。超时关闭连接时仍可取得已传输的字节数。
func readIMAPBody(data *imapclient.FetchMessageData, progress io.Writer) (*imapclient.FetchMessageBuffer, error) {
	msg := &imapclient.FetchMessageBuffer{SeqNum: data.SeqNum}
	for item := data.Next(); item != nil; item = data.Next() {
		switch v := item.(type) {
		case imapclient.FetchItemDataUID:
			msg.UID = v.UID
		case imapclient.FetchItemDataFlags:
			msg.Flags = v.Flags
		case imapclient.FetchItemDataRFC822Size:
			msg.RFC822Size = v.Size
		case imapclient.FetchItemDataInternalDate:
			msg.InternalDate = v.Time
		case imapclient.FetchItemDataBodySection:
			if v.Literal == nil {
				continue
			}
			expected := v.Literal.Size()
			raw, err := io.ReadAll(io.TeeReader(v.Literal, progress))
			if err != nil {
				return nil, err
			}
			if expected != int64(len(raw)) {
				return nil, io.ErrUnexpectedEOF
			}
			msg.BodySection = append(msg.BodySection, imapclient.FetchBodySectionBuffer{Section: v.Section, Bytes: raw})
		}
	}
	return msg, nil
}
