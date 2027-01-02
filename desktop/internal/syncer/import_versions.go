package syncer

import (
	"context"
	"net"
	"slices"

	"github.com/emersion/go-imap/v2"
)

// UIDVALIDITY 只在单个目录内有意义。多个目录版本相同时，先交叉核对信封，
// 只有唯一目录里的 UID、邮件编号均匹配时才读取原件。
func (r *ImportReader) locateByVersion(ctx context.Context, refs []ImportLookup, indices []int, known map[string]uint32) (map[int]string, bool) {
	versions, err := r.listVersions(ctx, known)
	if isConnectionLevelError(err) && r.reopen(ctx) {
		versions, err = r.listVersions(ctx, known)
	}
	if isConnectionLevelError(err) || ctx.Err() != nil {
		return nil, false
	}
	result := make(map[int]string)
	byVersion := make(map[uint32][]int)
	for _, i := range indices {
		version := refs[i].Validity
		names := versions[version]
		switch {
		case len(names) == 1:
			result[i] = names[0]
		case len(names) > 1 && len(names) <= 16:
			byVersion[version] = append(byVersion[version], i)
		}
	}
	for version, rows := range byVersion {
		matches, err := r.checkLocations(ctx, refs, rows, version, versions[version])
		if isConnectionLevelError(err) || ctx.Err() != nil || r.cli == nil {
			return nil, false
		}
		for id, name := range matches {
			result[id] = name
		}
	}
	return result, true
}

func (r *ImportReader) checkLocations(ctx context.Context, refs []ImportLookup, indices []int, version uint32, names []string) (map[int]string, error) {
	matches := map[int]string{}
	for _, name := range names {
		selection, err := r.examine(ctx, name)
		if err != nil || selection == nil || selection.UIDValidity != version {
			return nil, err
		}
		if selection.NumMessages == 0 {
			continue
		}
		for chunk := range slices.Chunk(indices, 64) {
			meta, err := r.lookupEnvelopes(ctx, name, refs, chunk, version)
			if err != nil {
				return nil, err
			}
			for _, idx := range chunk {
				ref := refs[idx]
				env := meta[imap.UID(ref.UID)]
				if env.message != ref.MessageID {
					continue
				}
				if _, exists := matches[idx]; exists || env.deleted {
					matches[idx] = ""
				} else {
					matches[idx] = name
				}
			}
		}
	}
	return matches, nil
}

// 只读取文件夹版本，不枚举其中的邮件。旧服务器逐个查询时限制请求数，版本不全时放弃推断。
func (r *ImportReader) listVersions(ctx context.Context, known map[string]uint32) (map[uint32][]string, error) {
	cli := r.cli
	if cli == nil || ctx.Err() != nil {
		return nil, net.ErrClosed
	}
	var unknown []string
	for name, box := range r.catalog.names {
		if !box.NoSelect && known[name] == 0 {
			unknown = append(unknown, name)
		}
	}
	opts := &imap.StatusOptions{UIDValidity: true}
	if len(unknown) > 1 && cli.Caps().Has(imap.CapListStatus) {
		boxes, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "LIST STATUS", func() ([]*imap.ListData, error) {
			return cli.List("", "*", &imap.ListOptions{ReturnStatus: opts}).Collect()
		})
		if isConnectionLevelError(err) {
			return nil, err
		}
		if err == nil {
			for _, b := range boxes {
				if b.Status != nil && known[b.Mailbox] == 0 {
					known[b.Mailbox] = b.Status.UIDValidity
				}
			}
			unknown = slices.DeleteFunc(unknown, func(name string) bool { return known[name] != 0 })
		}
	}
	if len(unknown) > 32 {
		return nil, nil
	}
	for _, name := range unknown {
		data, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "STATUS", func() (*imap.StatusData, error) {
			return cli.Status(name, opts).Wait()
		})
		if err != nil || data == nil || data.UIDValidity == 0 || data.Mailbox != name {
			return nil, err
		}
		known[name] = data.UIDValidity
	}
	locations := make(map[uint32][]string)
	for name, box := range r.catalog.names {
		if !box.NoSelect {
			version := known[name]
			locations[version] = append(locations[version], name)
		}
	}
	return locations, nil
}
