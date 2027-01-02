package syncer

import (
	"context"
	"io"
	"slices"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/mailproto"
)

// ImportOriginal 只在当前导入过程中存在，客户端提供的文件夹和 UID 不能直接用于关联线上邮件。
type ImportOriginal struct {
	Raw      []byte
	listed   time.Time
	owner    importAccount
	box      mailproto.DiscoveredMailbox
	uid      imap.UID
	validity uint32
}

type importEnvelope struct {
	raw     []byte
	message string
	size    int64
	deleted bool
}

func (r *ImportReader) lookupEnvelopes(ctx context.Context, name string, refs []ImportLookup, indices []int, validity uint32) (map[imap.UID]importEnvelope, error) {
	var keys []imap.UID
	for _, index := range indices {
		ref := refs[index]
		if ref.Validity == validity && ref.UID != 0 {
			keys = append(keys, imap.UID(ref.UID))
		}
	}
	if len(keys) == 0 {
		return nil, nil
	}
	meta, err := r.envelopes(ctx, keys)
	if isConnectionLevelError(err) && r.retry(ctx, name, validity) {
		return r.envelopes(ctx, keys)
	}
	return meta, err
}

func (r *ImportReader) envelopes(ctx context.Context, keys []imap.UID) (map[imap.UID]importEnvelope, error) {
	cli := r.cli
	set := buildCompactUIDSet(keys)
	return runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "UID FETCH ENVELOPE", func() (map[imap.UID]importEnvelope, error) {
		out := make(map[imap.UID]importEnvelope, len(keys))
		cmd := cli.Fetch(set, &imap.FetchOptions{UID: true, Envelope: true, Flags: true, RFC822Size: true})
		for data := cmd.Next(); data != nil; data = cmd.Next() {
			var uid imap.UID
			var env importEnvelope
			for item := data.Next(); item != nil; item = data.Next() {
				switch v := item.(type) {
				case imapclient.FetchItemDataUID:
					uid = v.UID
				case imapclient.FetchItemDataFlags:
					env.deleted = slices.Contains(v.Flags, imap.FlagDeleted)
				case imapclient.FetchItemDataRFC822Size:
					env.size = v.Size
				case imapclient.FetchItemDataEnvelope:
					if v.Envelope != nil {
						env.message = v.Envelope.MessageID
					}
				}
			}
			if uid != 0 && set.Contains(uid) && env.size > 0 {
				if _, ok := out[uid]; ok {
					env.deleted = true
				}
				out[uid] = env
			}
		}
		return out, cmd.Close()
	})
}

func (r *ImportReader) original(ctx context.Context, ref ImportLookup, name string, validity uint32, meta map[imap.UID]importEnvelope) (*ImportOriginal, error) {
	uid := imap.UID(ref.UID)
	env := meta[uid]
	// POP 来源、移动过的邮件或目录重建后，按原始编号搜索，只接受唯一结果。
	if ref.Validity != validity || env.message != ref.MessageID {
		if ref.FormatOnly {
			return nil, nil
		}
		found, err := searchImportUID(ctx, r.cli, ref.MessageID)
		if err != nil || found == 0 {
			return nil, err
		}
		uid = found
		one, err := r.envelopes(ctx, []imap.UID{uid})
		if err != nil {
			return nil, err
		}
		env = one[uid]
	}
	if env.deleted || env.size <= 0 || env.size > 100<<20 || env.message != "" && env.message != ref.MessageID {
		return nil, errImportConflict
	}
	raw := env.raw
	if raw == nil {
		err := streamIMAPSection(ctx, r.cli, uid, &imap.FetchItemBodySection{Peek: true}, downloadTimeout(env.size), env.size, func(reader io.Reader) error {
			var readErr error
			raw, readErr = io.ReadAll(reader)
			return readErr
		})
		if err != nil {
			return nil, err
		}
	}
	if int64(len(raw)) != env.size {
		return nil, errImportConflict
	}
	header := mailproto.ExtractRawHeaderBlock(raw)
	ids := mailproto.ExtractRawHeaderValues(header, "Message-ID")
	if len(ids) != 1 || mailproto.ArchiveMessageID(ids[0]) != ref.MessageID {
		return nil, errImportConflict
	}
	return &ImportOriginal{Raw: raw, listed: r.listed, owner: r.owner, box: r.catalog.names[name], uid: uid, validity: validity}, nil
}
