package foxindex

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"

	"omnimail/internal/mailimport/clients"
)

type boxLists struct {
	all, unread, sent, draft, spam map[uint32]bool
	preferred                      map[uint32]string
}

func (b *boxLists) load(ctx context.Context, src *clients.FoxIndex) error {
	var err error
	if b.all, err = readBox(ctx, src.Files["Boxes/all.box"]); err != nil {
		return err
	}
	b.unread, _ = readBox(ctx, src.Files["Boxes/unread.box"])
	b.sent, _ = readBox(ctx, src.Files["Boxes/sent.box"])
	b.draft, _ = readBox(ctx, src.Files["Boxes/draft.box"])
	b.spam, _ = readBox(ctx, src.Files["Boxes/spam.box"])
	return ctx.Err()
}

// 同一封邮件存在多份时优先保留明确的已发送、草稿和垃圾邮件标记。
func (b *boxLists) group(ids map[uint32]uint32, files map[uint32]bool) {
	b.preferred = map[uint32]string{}
	for id, ref := range ids {
		if !files[id] || b.all != nil && !b.all[id] {
			continue
		}
		label := b.label(id)
		current := b.preferred[ref]
		if current == "" || label == "Sent" || label == "Drafts" && current != "Sent" || label == "Junk" && current == "INBOX" {
			b.preferred[ref] = label
		}
	}
}

func (b *boxLists) label(id uint32) string {
	switch {
	case b.sent[id]:
		return "Sent"
	case b.draft[id]:
		return "Drafts"
	case b.spam[id]:
		return "Junk"
	}
	return "INBOX"
}

// 7.2 的系统文件夹是小端序的编号集合，不包含邮件原件。
func readBox(ctx context.Context, src clients.File) (map[uint32]bool, error) {
	if src.Path == "" {
		return nil, nil
	}
	if src.SizeBytes < 64 || src.SizeBytes%4 != 0 || src.SizeBytes > 16<<20 {
		return nil, errIndex
	}
	f, err := src.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	reader := bufio.NewReaderSize(f, 64<<10)
	var buf [64]byte
	if _, err = io.ReadFull(reader, buf[:]); err != nil || string(buf[:8]) != "LSTG\x01\x00\x01\x00" {
		return nil, errIndex
	}
	ids := make(map[uint32]bool)
	for pos := int64(64); pos < src.SizeBytes; pos += 4 {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if _, err = io.ReadFull(reader, buf[:4]); err != nil {
			return nil, errIndex
		}
		if id := binary.LittleEndian.Uint32(buf[:4]); id != 0 && id != deleted {
			ids[id] = true
		}
	}
	if err = checkFile(f, src); err != nil {
		return nil, err
	}
	return ids, nil
}
