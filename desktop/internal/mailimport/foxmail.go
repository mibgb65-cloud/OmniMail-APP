package mailimport

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"mime"
	"net/mail"
	"path/filepath"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport/clients"
)

// Foxmail ARCF v1 及旧式 BOX 使用相同的 16 字节记录分隔符。
var foxMarker = []byte{0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x53, 13, 10}
var errFoxmail = apperr.New(apperr.CodeInvalidInput, "无法读取此版本的 Foxmail 存档")

func produceFoxmail(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem) {
	base := filepath.Base(f.Path)
	label := archiveFolder(f)
	err := walkFoxmail(ctx, f, func(i int, raw []byte, readErr error) {
		sendWork(ctx, out, rawWorkItem{sourceLabel: fmt.Sprintf("%s#%d", base, i), subdir: label, modTime: f.ModTime, raw: raw, readErr: readErr})
	})
	sendWork(ctx, out, rawWorkItem{sourceLabel: base, fileDone: true, fileBytes: f.SizeBytes, readErr: err})
}

func walkFoxmail(ctx context.Context, f DiscoveredFile, visit func(int, []byte, error)) error {
	file, err := f.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	var offsets map[int64]bool
	if f.Kind == SourceBOX {
		offsets, err = readBoxIndex(ctx, f)
		if err != nil {
			return err
		}
	} else {
		var header [len(clients.FoxArchiveHeader)]byte
		if _, err = file.ReadAt(header[:], 0); err != nil || string(header[:]) != clients.FoxArchiveHeader {
			return errFoxmail
		}
	}
	// 顺序定位边界，再按范围读取单封邮件，避免把索引区或整份归档载入内存。
	var start int64
	count := 0
	flush := func(end int64) {
		if start == 0 {
			return
		}
		if offsets != nil {
			marker := start - int64(len(foxMarker))
			active := offsets[marker] || offsets[start]
			delete(offsets, marker)
			delete(offsets, start)
			if !active {
				return
			}
		}
		count++
		if end-start > MaxSingleMessageBytes {
			visit(count, nil, errMBOXMessageTooLarge)
			return
		}
		if end <= start {
			visit(count, nil, errFoxmail)
			return
		}
		raw := make([]byte, end-start)
		if _, err := file.ReadAt(raw, start); err != nil {
			visit(count, nil, errFoxmail)
			return
		}
		msg, parseErr := foxMIME(raw)
		visit(count, msg, parseErr)
	}
	buf := make([]byte, 128<<10)
	for pos := int64(0); pos < f.SizeBytes; {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, err := file.ReadAt(buf, pos)
		if err != nil && err != io.EOF {
			return errFoxmail
		}
		for off := 0; off < n; {
			at := bytes.Index(buf[off:n], foxMarker)
			if at < 0 {
				break
			}
			off += at
			flush(pos + int64(off))
			if ctx.Err() != nil {
				return ctx.Err()
			}
			off += len(foxMarker)
			start = pos + int64(off)
		}
		if n < len(buf) || pos+int64(n) >= f.SizeBytes {
			break
		}
		pos += int64(n - len(foxMarker) + 1)
	}
	flush(f.SizeBytes)
	if start == 0 || len(offsets) > 0 {
		return errFoxmail
	}
	return nil
}

// BOX 只迁移索引中有效的在用记录，跳过已删除和未引用的内容。
func readBoxIndex(ctx context.Context, f DiscoveredFile) (map[int64]bool, error) {
	if f.Index == nil {
		return nil, errFoxmail
	}
	file, err := f.Index.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	r := bufio.NewReader(file)
	var header [64]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, errFoxmail
	}
	var entry [176]byte
	count := int64(binary.LittleEndian.Uint32(header[5:9]))
	if count == 0 || count > 2_000_000 || count != (f.Index.SizeBytes-64)/176 {
		return nil, errFoxmail
	}
	offsets := make(map[int64]bool)
	for range count {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if _, err := io.ReadFull(r, entry[:]); err != nil {
			return nil, errFoxmail
		}
		if binary.LittleEndian.Uint32(entry[:4]) == 0 || entry[4] == 1 {
			continue
		}
		offset := int64(binary.LittleEndian.Uint32(entry[5:9]))
		if offset >= f.SizeBytes || entry[4] != 0 {
			return nil, errFoxmail
		}
		offsets[offset] = true
	}
	return offsets, nil
}

func foxMIME(raw []byte) ([]byte, error) {
	sep := bytes.Index(raw, []byte("\r\n\r\n"))
	if sep < 0 || sep > 1<<20 {
		return nil, errFoxmail
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw[:sep+4]))
	if err != nil || (msg.Header.Get("From") == "" && msg.Header.Get("Message-ID") == "") {
		return nil, errFoxmail
	}
	// 归档在 MIME 终止行之后可能带有 UTF-16 索引，只保留原始邮件。
	kind, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if strings.HasPrefix(kind, "multipart/") && params["boundary"] != "" {
		end := []byte("\r\n--" + params["boundary"] + "--")
		i := bytes.Index(raw[sep+2:], end)
		if i < 0 {
			return nil, errFoxmail
		}
		pos := sep + 2 + i + len(end)
		if bytes.HasPrefix(raw[pos:], []byte("\r\n")) {
			pos += 2
		}
		return raw[:pos], nil
	}
	if bytes.IndexByte(raw, 0) >= 0 {
		return nil, errFoxmail
	}
	return raw, nil
}
