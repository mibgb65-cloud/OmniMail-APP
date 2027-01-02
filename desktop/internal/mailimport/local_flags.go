package mailimport

import (
	"bytes"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

type localFlags struct {
	received                                           time.Time
	textOnly                                           bool
	known, read, starred, removed, partial, incomplete bool
}

var errPartialMessage = apperr.New(apperr.CodeInvalidInput, "Thunderbird 仅缓存了部分邮件内容")

func readLocalFlags(f DiscoveredFile, raw []byte) localFlags {
	if f.Thunderbird {
		if flags := mozillaFlags(raw); flags.known || flags.removed || flags.partial {
			return flags
		}
	}
	if !f.Maildir {
		return localFlags{}
	}
	name := filepath.Base(f.Path)
	// Maildir 在 Windows 上也会使用 ! 代替文件名中的冒号。
	pos := strings.LastIndexAny(name, ":!")
	if pos < 0 || !strings.HasPrefix(name[pos+1:], "2,") {
		return localFlags{known: filepath.Base(filepath.Dir(f.Path)) == "new"}
	}
	flags, _, _ := strings.Cut(name[pos+3:], ",")
	return localFlags{known: true, read: strings.Contains(flags, "S"), starred: strings.Contains(flags, "F"), removed: strings.Contains(flags, "T")}
}

// Thunderbird 在压缩邮件夹前仍会保留已删除的记录。仅检查本机存储的邮件头。
func mozillaFlags(raw []byte) localFlags {
	headers := raw[:min(len(raw), 64<<10)]
	var flags uint64
	var known bool
	for len(headers) > 0 {
		line, rest, _ := bytes.Cut(headers, []byte("\n"))
		headers = rest
		line = bytes.TrimSuffix(line, []byte("\r"))
		if len(line) == 0 {
			break
		}
		name, value, _ := bytes.Cut(line, []byte(":"))
		key := bytes.EqualFold(name, []byte("X-Mozilla-Status"))
		if !key && !bytes.EqualFold(name, []byte("X-Mozilla-Status2")) {
			continue
		}
		n, err := strconv.ParseUint(string(bytes.TrimSpace(value)), 16, 32)
		if err == nil {
			flags |= n
			known = known || key
		}
	}
	return localFlags{known: known, read: flags&1 != 0, starred: flags&4 != 0, removed: flags&(0x0008|0x00200000) != 0, partial: flags&0x0400 != 0}
}
