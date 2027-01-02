package mailimport

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"strings"

	"omnimail/internal/apperr"
)

var errMBOXMessageTooLarge = apperr.New(apperr.CodeInvalidInput, "单封邮件超过最大体积限制")

// StreamMBOX 按 RFC 4155 / mboxo / mboxrd 规则流式切分 .mbox 归档中的每封邮件。
// onMessage 返回非 nil error 时提前中止读取。
func StreamMBOX(ctx context.Context, r io.Reader, maxMsgBytes int64, onMessage func(idx int, raw []byte) error) error {
	if maxMsgBytes <= 0 {
		maxMsgBytes = MaxSingleMessageBytes
	}
	br := bufio.NewReaderSize(r, 256*1024)
	var buf bytes.Buffer
	inMsg := false
	oversized := false
	msgIdx := 0
	continuation := false

	flush := func() error {
		if !inMsg {
			return nil
		}
		defer func() {
			buf.Reset()
			oversized = false
		}()
		msgIdx++
		if oversized {
			return onMessage(msgIdx, nil)
		}
		raw := trimTrailingMBOXBlankLines(buf.Bytes())
		if len(raw) == 0 {
			return nil
		}
		copied := make([]byte, len(raw))
		copy(copied, raw)
		return onMessage(msgIdx, copied)
	}

	for {
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		// ReadSlice 让超长的单行附件也受单封大小限制，每个分片均响应取消。
		first := !continuation
		line, err := br.ReadSlice('\n')
		continuation = errors.Is(err, bufio.ErrBufferFull)
		if first && !continuation && isMBOXSeparatorLine(line) {
			if errFlush := flush(); errFlush != nil {
				return errFlush
			}
			inMsg = true
		} else {
			// 允许导出的第一封邮件直接以邮件头开头。
			if !inMsg && first && bytes.Contains(line, []byte(":")) {
				inMsg = true
			}
			if inMsg && !oversized {
				if first {
					line = unescapeMBOXFromLine(line)
				}
				if int64(buf.Len()+len(line)) > maxMsgBytes {
					oversized = true
					buf.Reset()
				} else {
					buf.Write(line)
				}
			}
		}
		if continuation {
			continue
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
	}
	return flush()
}

// isMBOXSeparatorLine 识别标准 mbox 的 "From <sender> <timestamp>" 分隔行。
func isMBOXSeparatorLine(line []byte) bool {
	if !bytes.HasPrefix(line, []byte("From ")) {
		return false
	}
	// 排除普通邮件头 "From: ..."（已经由 "From " 排除），再检查至少包含 sender 和时间部分
	s := strings.TrimSpace(string(line[5:]))
	if s == "" {
		return false
	}
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return false
	}
	// 常见格式如: From user@example.com Mon Jan 02 15:04:05 2006 或带年份/冒号时间
	for _, f := range fields[1:] {
		if strings.Contains(f, ":") && len(f) >= 4 {
			return true
		}
	}
	return false
}

// unescapeMBOXFromLine 还原 mboxrd / mboxo 对正文中 ">From " 行的转义。
func unescapeMBOXFromLine(line []byte) []byte {
	i := 0
	for i < len(line) && line[i] == '>' {
		i++
	}
	if i > 0 && bytes.HasPrefix(line[i:], []byte("From ")) {
		return line[1:]
	}
	return line
}

func trimTrailingMBOXBlankLines(b []byte) []byte {
	for len(b) >= 2 && b[len(b)-2] == '\r' && b[len(b)-1] == '\n' {
		b = b[:len(b)-2]
	}
	for len(b) >= 1 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}
	return b
}
