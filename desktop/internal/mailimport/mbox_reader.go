package mailimport

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
)

var errMBOXMessageTooLarge = errors.New("单封邮件超过最大体积限制")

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
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			if isMBOXSeparatorLine(line) {
				if errFlush := flush(); errFlush != nil {
					return errFlush
				}
				inMsg = true
				continue
			}
			if !inMsg {
				// 某些简化导出的 .mbox 首行可能省略 From 分隔符，若直接遇到邮件头也宽容接管
				trimmed := bytes.TrimSpace(line)
				if len(trimmed) > 0 && bytes.Contains(trimmed, []byte(":")) {
					inMsg = true
				} else {
					if errors.Is(err, io.EOF) {
						break
					}
					continue
				}
			}
			if !oversized {
				unescaped := unescapeMBOXFromLine(line)
				if int64(buf.Len()+len(unescaped)) > maxMsgBytes {
					oversized = true
					buf.Reset()
				} else {
					buf.Write(unescaped)
				}
			}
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
