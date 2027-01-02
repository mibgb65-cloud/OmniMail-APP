package mailimport

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
	"strings"

	"howett.net/plist"
	"omnimail/internal/apperr"
)

func readSingleMessage(f DiscoveredFile) ([]byte, localFlags, error) {
	if f.Kind != SourceEMLX && f.Kind != SourceFoxCache && f.SizeBytes > MaxSingleMessageBytes {
		return nil, localFlags{}, errMBOXMessageTooLarge
	}
	file, err := f.Open()
	if err != nil {
		return nil, localFlags{}, err
	}
	defer file.Close()
	switch f.Kind {
	case SourceFoxCache:
		raw, err := readFoxCache(file, f.FoxKey)
		return raw, localFlags{}, err
	case SourceEMLX:
		raw, flags, err := readEMLX(file, f.SizeBytes)
		if err == nil && len(f.AppleParts) > 0 && !flags.removed {
			raw, err = restoreAppleParts(raw, f.AppleParts)
		}
		return raw, flags, err
	}
	raw, err := io.ReadAll(io.LimitReader(file, MaxSingleMessageBytes+1))
	if len(raw) > MaxSingleMessageBytes {
		return nil, localFlags{}, errMBOXMessageTooLarge
	}
	return raw, readLocalFlags(f, raw), err
}

// 首行是 MIME 字节数，尾部 plist 仅记录本地状态，不属于邮件原文。
func readEMLX(r io.Reader, size int64) ([]byte, localFlags, error) {
	br := bufio.NewReaderSize(r, 4096)
	line, err := br.ReadSlice('\n')
	if err != nil || len(line) > 32 {
		return nil, localFlags{}, apperr.New(apperr.CodeInvalidInput, "EMLX 长度行无效")
	}
	n, err := strconv.ParseUint(strings.TrimSpace(string(line)), 10, 63)
	if err != nil || n == 0 || int64(n) > size-int64(len(line)) {
		return nil, localFlags{}, apperr.New(apperr.CodeInvalidInput, "EMLX 邮件不完整")
	}
	if n > MaxSingleMessageBytes {
		return nil, localFlags{}, errMBOXMessageTooLarge
	}
	raw := make([]byte, int(n))
	if _, err = io.ReadFull(br, raw); err != nil {
		return nil, localFlags{}, err
	}
	return raw, appleFlags(br), nil
}

func appleFlags(r io.Reader) localFlags {
	const limit = 256 << 10
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(raw) > limit {
		return localFlags{}
	}
	raw = bytes.TrimLeft(raw, " \t\r\n")
	if !bytes.HasPrefix(raw, []byte("<")) && !bytes.HasPrefix(raw, []byte("bplist00")) {
		return localFlags{}
	}
	var meta struct {
		Flags *uint64 `plist:"flags"`
	}
	if _, err = plist.Unmarshal(raw, &meta); err != nil || meta.Flags == nil {
		return localFlags{}
	}
	flags := *meta.Flags
	return localFlags{known: true, read: flags&1 != 0, removed: flags&2 != 0, starred: flags&16 != 0}
}
