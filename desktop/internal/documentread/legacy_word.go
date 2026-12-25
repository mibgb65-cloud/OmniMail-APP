package documentread

import (
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"unicode/utf16"

	"github.com/richardlehane/mscfb"
	"golang.org/x/text/encoding/charmap"
)

func readLegacyWord(src io.ReaderAt, sink *textPage) error {
	compound, err := mscfb.New(src)
	if err != nil {
		return err
	}
	streams := map[string][]byte{}
	for _, file := range compound.File {
		if file.Name != "WordDocument" && file.Name != "0Table" && file.Name != "1Table" {
			continue
		}
		if file.Size > maxExpandedBytes {
			return errors.New("Word 文档体积过大，请读取原文件")
		}
		raw, err := io.ReadAll(io.LimitReader(file, maxExpandedBytes+1))
		if err != nil {
			return err
		}
		streams[file.Name] = raw
	}
	word := streams["WordDocument"]
	if len(word) < 34 || binary.LittleEndian.Uint16(word) != 0xa5ec {
		return errors.New("无效的 Word 二进制文档")
	}
	flags := binary.LittleEndian.Uint16(word[10:])
	if flags&0x0100 != 0 || flags&0x8000 != 0 {
		return errors.New("Word 文件已加密，需要文件密码")
	}
	tableName := "0Table"
	if flags&0x0200 != 0 {
		tableName = "1Table"
	}
	clx, err := wordPieceTable(word, streams[tableName])
	if err != nil {
		return err
	}
	if len(clx) < 4 {
		return errors.New("Word 文档内容结构不完整或已损坏，无法读取")
	}
	count := (len(clx) - 4) / 12
	if count < 0 || 4*(count+1)+8*count != len(clx) {
		return errors.New("Word 文档内容结构不完整或已损坏，无法读取")
	}
	for i := 0; i < count; i++ {
		start, end := binary.LittleEndian.Uint32(clx[i*4:]), binary.LittleEndian.Uint32(clx[(i+1)*4:])
		if end < start {
			return errors.New("Word 字符区间无效")
		}
		chars := uint64(end - start)
		fc := binary.LittleEndian.Uint32(clx[4*(count+1)+8*i+2:])
		compressed := fc&0x40000000 != 0
		offset, bytesPerChar := uint64(fc&0x3fffffff), uint64(2)
		if compressed {
			offset /= 2
			bytesPerChar = 1
		}
		length := chars * bytesPerChar
		if offset+length > uint64(len(word)) {
			return errors.New("Word 文字数据越界")
		}
		raw := word[offset : offset+length]
		var text string
		if compressed {
			decoded, err := charmap.Windows1252.NewDecoder().Bytes(raw)
			if err != nil {
				return err
			}
			text = string(decoded)
		} else {
			units := make([]uint16, len(raw)/2)
			for n := range units {
				units[n] = binary.LittleEndian.Uint16(raw[n*2:])
			}
			text = string(utf16.Decode(units))
		}
		if err := sink.append(cleanWordText(text)); err != nil {
			return err
		}
	}
	return nil
}

func wordPieceTable(word, table []byte) ([]byte, error) {
	bad := errors.New("Word 文档内容结构不完整或已损坏，无法读取")
	// FIB 的三个可变长度数组分别以字数、双字数和 FC/LCB 对数计长。
	offset := 32
	words := int(binary.LittleEndian.Uint16(word[offset:]))
	offset += 2 + words*2
	if offset+2 > len(word) {
		return nil, bad
	}
	dwords := int(binary.LittleEndian.Uint16(word[offset:]))
	offset += 2 + dwords*4
	if offset+2 > len(word) {
		return nil, bad
	}
	pairs := int(binary.LittleEndian.Uint16(word[offset:]))
	offset += 2
	if pairs <= 33 || offset+34*8 > len(word) {
		return nil, bad
	}
	fc := uint64(binary.LittleEndian.Uint32(word[offset+33*8:]))
	size := uint64(binary.LittleEndian.Uint32(word[offset+33*8+4:]))
	if fc+size > uint64(len(table)) {
		return nil, bad
	}
	data := table[fc : fc+size]
	for len(data) > 0 && data[0] == 1 {
		if len(data) < 3 {
			return nil, bad
		}
		end := 3 + int(binary.LittleEndian.Uint16(data[1:]))
		if end > len(data) {
			return nil, bad
		}
		data = data[end:]
	}
	if len(data) < 5 || data[0] != 2 {
		return nil, bad
	}
	n := uint64(binary.LittleEndian.Uint32(data[1:]))
	if n > uint64(len(data)-5) {
		return nil, bad
	}
	return data[5 : 5+n], nil
}

func cleanWordText(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\r', '\v', '\f':
			return '\n'
		case 7:
			return '\t'
		}
		if r < 32 && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}
