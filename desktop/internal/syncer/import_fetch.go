package syncer

import (
	"context"
	"io"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func (r *ImportReader) readChunk(ctx context.Context, name string, validity uint32, refs []ImportLookup, chunk []int, mode lookupMode, visit func(int, *ImportOriginal, uint32)) bool {
	var meta map[imap.UID]importEnvelope
	if mode != byMessageID {
		var err error
		meta, err = r.lookupEnvelopes(ctx, name, refs, chunk, validity)
		if isConnectionLevelError(err) {
			return false
		}
	}
	if err := r.prefetch(ctx, refs, chunk, validity, meta); isConnectionLevelError(err) && !r.retry(ctx, name, validity) {
		return false
	}
	for _, i := range chunk {
		if ctx.Err() != nil {
			return false
		}
		ref := refs[i]
		direct := ref.Validity == validity && meta[imap.UID(ref.UID)].message == ref.MessageID
		if !direct && (mode == verifiedLocation || mode == originalFolder && r.checkOtherFolders(ref, validity)) {
			visit(i, nil, validity)
			continue
		}
		msg, err := r.original(ctx, ref, name, validity, meta)
		if isConnectionLevelError(err) {
			if !r.retry(ctx, name, validity) {
				return false
			}
			msg, err = r.original(ctx, ref, name, validity, meta)
			if isConnectionLevelError(err) {
				return false
			}
		}
		visit(i, msg, validity)
	}
	return true
}

// 对可直接定位的小邮件合并请求。单封较大时仍用按长度限流的读取流程，
// 服务器不接受批量读取时回到逐封核对，避免少量异常邮件阻断其余原件。
func (r *ImportReader) prefetch(ctx context.Context, refs []ImportLookup, chunk []int, validity uint32, meta map[imap.UID]importEnvelope) error {
	sizes := map[imap.UID]int64{}
	var keys []imap.UID
	var total int64
	for _, index := range chunk {
		ref := refs[index]
		uid := imap.UID(ref.UID)
		env := meta[uid]
		if ref.Validity != validity || env.message != ref.MessageID || env.deleted || sizes[uid] > 0 || env.size <= 0 || env.size > 1<<20 || total+env.size > maxFetchBatchBytes {
			continue
		}
		sizes[uid] = env.size
		total += env.size
		keys = append(keys, uid)
	}
	if len(keys) < 2 {
		return nil
	}
	cli := r.cli
	section := &imap.FetchItemBodySection{Peek: true}
	results, err := runIMAPWithTimeout(ctx, cli, downloadTimeout(total), "UID FETCH BODY.PEEK", func() ([]*imapclient.FetchMessageBuffer, error) {
		cmd := cli.Fetch(buildCompactUIDSet(keys), &imap.FetchOptions{UID: true, Flags: true, BodySection: []*imap.FetchItemBodySection{section}})
		budget := importBudget(total)
		var out []*imapclient.FetchMessageBuffer
		for data := cmd.Next(); data != nil; data = cmd.Next() {
			msg, err := readIMAPBody(data, &budget)
			if err != nil {
				_ = cli.Close()
				return nil, err
			}
			if sizes[msg.UID] != 0 && len(msg.BodySection) > 0 {
				out = append(out, msg)
			}
			if len(out) > len(keys) {
				_ = cli.Close()
				return nil, io.ErrUnexpectedEOF
			}
		}
		return out, cmd.Close()
	})
	if err != nil {
		return err
	}
	for _, msg := range results {
		env := meta[msg.UID]
		raw := msg.FindBodySection(section)
		if env.raw != nil || len(msg.BodySection) != 1 || int64(len(raw)) != env.size || slices.Contains(msg.Flags, imap.FlagDeleted) {
			env.deleted = true
		} else {
			env.raw = raw
		}
		meta[msg.UID] = env
	}
	return nil
}

// 防止服务器返回超过已声明大小的邮件，限制整个批次的内存占用。
type importBudget int64

func (b *importBudget) Write(data []byte) (int, error) {
	if importBudget(len(data)) > *b {
		return 0, io.ErrUnexpectedEOF
	}
	*b -= importBudget(len(data))
	return len(data), nil
}
