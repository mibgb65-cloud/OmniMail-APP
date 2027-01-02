// Package foxindex 读取 Foxmail 7.2 在本机保存的明文搜索索引。
package foxindex

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"

	"omnimail/internal/mailimport/clients"
)

var errIndex = errors.New("无法读取 Foxmail 的邮件索引")

const (
	active  = 0xa1c23fae
	deleted = 0xffffffff
)

type row struct{ id, value, extra uint32 }

// KVLS 以大端序保存固定宽度的键值。表头的条数不包含追加区，需检查所有槽位的有效标记。
func scan(ctx context.Context, src clients.File, keyBytes, valueBytes int, visit func(row) error) error {
	width := 4 + keyBytes + valueBytes
	if src.SizeBytes < 32 || (src.SizeBytes-32)%int64(width) != 0 || src.SizeBytes > 128<<20 {
		return errIndex
	}
	f, err := src.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64<<10)
	var buf [32]byte
	uint32At := binary.BigEndian.Uint32
	if _, err = io.ReadFull(r, buf[:]); err != nil || string(buf[:4]) != "KVLS" || uint32At(buf[4:]) != 0x10002 ||
		uint32At(buf[8:]) != uint32(keyBytes) || uint32At(buf[12:]) != uint32(valueBytes) {
		return errIndex
	}
	for pos := int64(32); pos < src.SizeBytes; pos += int64(width) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if _, err = io.ReadFull(r, buf[:width]); err != nil {
			return errIndex
		}
		switch uint32At(buf[:]) {
		case 0, deleted:
			continue
		case active:
		default:
			return errIndex
		}
		item := row{id: uint32At(buf[4:]), value: uint32At(buf[4+keyBytes:])}
		if valueBytes == 8 {
			item.extra = uint32At(buf[8+keyBytes:])
		}
		if err := visit(item); err != nil {
			return err
		}
	}
	return checkFile(f, src)
}

func checkFile(f *os.File, src clients.File) error {
	info, err := f.Stat()
	if err != nil || info.Size() != src.SizeBytes || !info.ModTime().Equal(src.ModTime) {
		return errIndex
	}
	return nil
}

func numbers(ctx context.Context, src clients.File) (map[uint32]uint32, error) {
	values := make(map[uint32]uint32)
	err := scan(ctx, src, 4, 4, func(r row) error {
		if _, ok := values[r.id]; ok || len(values) >= 2_000_000 {
			return errIndex
		}
		values[r.id] = r.value
		return nil
	})
	return values, err
}
