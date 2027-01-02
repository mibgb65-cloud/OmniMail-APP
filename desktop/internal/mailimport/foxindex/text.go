package foxindex

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"omnimail/internal/mailimport/clients"
)

type span struct{ offset, length uint32 }

type textTable struct {
	spans  map[uint32]span
	file   *os.File
	source clients.File
}

func (t *textTable) open(ctx context.Context, src *clients.FoxIndex, base string) error {
	t.source = src.Files[base+".rec0"]
	f, err := t.source.Open()
	if err != nil {
		return errIndex
	}
	t.file = f
	var magic [4]byte
	if _, err := f.ReadAt(magic[:], 0); err != nil || string(magic[:]) != "RECF" {
		return errIndex
	}
	t.spans = make(map[uint32]span)
	return scan(ctx, src.Files[base+".map"], 4, 8, func(r row) error {
		if _, ok := t.spans[r.id]; ok || len(t.spans) >= 2_000_000 {
			return errIndex
		}
		t.spans[r.id] = span{r.value, r.extra}
		return nil
	})
}

// RECF 的记录偏移由同名表给出，记录头中的长度以小端序存放。仅按需要读取当前邮件。
func (t *textTable) bytes(id, limit uint32) ([]byte, error) {
	s, ok := t.spans[id]
	if !ok || t.file == nil {
		return nil, errIndex
	}
	if s.offset == 0 && s.length == 0 {
		return nil, nil
	}
	if s.offset < 128 || s.offset%64 != 0 || s.length > limit || int64(s.offset)+12+int64(s.length) > t.source.SizeBytes {
		return nil, errIndex
	}
	var header [12]byte
	if _, err := t.file.ReadAt(header[:], int64(s.offset)); err != nil || header[0] != 0xf4 || header[1] != 0xea || header[2] < 6 || header[2] > 30 ||
		binary.LittleEndian.Uint32(header[3:]) != s.length || s.length+12 > 1<<header[2] {
		return nil, errIndex
	}
	raw := make([]byte, s.length)
	if _, err := t.file.ReadAt(raw, int64(s.offset)+12); err != nil || checkFile(t.file, t.source) != nil {
		return nil, errIndex
	}
	return raw, nil
}

// 纯图片邮件可能只有内嵌资源。它们也需要找回原件，但不算作普通附件。
func (t *textTable) parts(id uint32, indexed int) (bool, int, bool) {
	raw, _ := t.bytes(id, 512<<10)
	files, count := expectedParts(raw, indexed)
	return files, count, bytes.Contains(bytes.ToLower(raw), []byte("content-type: text/html"))
}

func expectedParts(raw []byte, indexed int) (bool, int) {
	parts := bytes.ToLower(raw)
	outer, nested := outerPartHeaders(parts)
	files := max(indexed, bytes.Count(parts, []byte("content-disposition: attachment")), bytes.Count(parts, []byte("filename=")))
	if files == 0 && bytes.Contains(parts, []byte("attachment")) {
		files = 1
	}
	media := 0
	for _, kind := range []string{"image/", "video/", "audio/", "application/"} {
		media += bytes.Count(outer, []byte("content-type: "+kind))
	}
	if nested {
		return true, max(indexed, media+1)
	}
	return files > 0, max(files, media)
}

func (t *textTable) read(id, limit uint32, wide bool) (string, error) {
	raw, err := t.bytes(id, limit)
	if err != nil {
		return "", err
	}
	var text string
	if wide {
		if len(raw)%2 != 0 {
			return "", errIndex
		}
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(raw[i*2:])
		}
		text = string(utf16.Decode(units))
	} else {
		if !utf8.Valid(raw) {
			return "", errIndex
		}
		text = string(raw)
	}
	if strings.IndexByte(text, 0) >= 0 {
		return "", errIndex
	}
	return text, nil
}
