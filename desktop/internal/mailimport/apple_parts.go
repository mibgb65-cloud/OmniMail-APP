package mailimport

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
)

var errAppleParts = apperr.New(apperr.CodeInvalidInput, "Apple Mail 的外置附件缺失、内容不完整或格式不兼容")

type appleMessage struct {
	parts    map[string]DiscoveredFile
	buf      bytes.Buffer
	left     int64
	restored int
}

func (m *appleMessage) Write(data []byte) (int, error) {
	if len(data) > MaxSingleMessageBytes-m.buf.Len() {
		return 0, errMBOXMessageTooLarge
	}
	return m.buf.Write(data)
}

func restoreAppleParts(raw []byte, files map[string]DiscoveredFile) ([]byte, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, errAppleParts
	}
	end := bytes.Index(raw, []byte("\n\n"))
	start := bytes.Index(raw, []byte("\r\n\r\n"))
	if start >= 0 && (end < 0 || start < end) {
		end = start + 4
	} else if end >= 0 {
		end += 2
	}
	if end < 0 {
		return nil, errAppleParts
	}
	m := appleMessage{parts: files, left: 50 << 20}
	m.buf.Write(raw[:end])
	if err = m.multipart(&m, msg.Body, msg.Header.Get("Content-Type"), "", 0); err != nil {
		return nil, err
	}
	if m.restored == 0 {
		return nil, errAppleParts
	}
	return m.buf.Bytes(), nil
}

// 复用原有 MIME 边界、正文和内嵌资源标识。仅空的 Apple 占位部件会被替换。
func (m *appleMessage) multipart(dst io.Writer, src io.Reader, kind, prefix string, depth int) error {
	mt, params, err := mime.ParseMediaType(kind)
	boundary := params["boundary"]
	if depth >= 24 || err != nil || !strings.HasPrefix(mt, "multipart/") || boundary == "" {
		return errAppleParts
	}
	reader := multipart.NewReader(src, boundary)
	writer := multipart.NewWriter(dst)
	if err = writer.SetBoundary(boundary); err != nil {
		return errAppleParts
	}
	for index := 1; index <= 4097; index++ {
		p, err := reader.NextRawPart()
		if err == io.EOF {
			return writer.Close()
		}
		if err != nil || index > 4096 {
			return errAppleParts
		}
		id := prefix + strconv.Itoa(index)
		kind := p.Header.Get("Content-Type")
		nested := strings.HasPrefix(strings.ToLower(kind), "multipart/")
		external := !nested && p.Header.Get("X-Apple-Content-Length") != ""
		if external {
			head, err := io.ReadAll(io.LimitReader(p, 1024))
			if err != nil || len(head) == 1024 || len(bytes.TrimSpace(head)) != 0 {
				return errAppleParts
			}
			p.Header.Del("X-Apple-Content-Length")
			p.Header.Set("Content-Transfer-Encoding", "base64")
		}
		part, err := writer.CreatePart(p.Header)
		if err != nil {
			return err
		}
		switch {
		case nested:
			err = m.multipart(part, p, kind, id+".", depth+1)
		case external:
			err = m.attach(part, id)
		default:
			_, err = io.Copy(part, p)
		}
		if err != nil {
			return err
		}
	}
	return errAppleParts
}

func (m *appleMessage) attach(dst io.Writer, id string) error {
	part, ok := m.parts[id]
	if !ok {
		return errAppleParts
	}
	if part.SizeBytes > m.left {
		return errMBOXMessageTooLarge
	}
	file, err := part.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	m.left -= part.SizeBytes
	m.restored++
	// 57 字节对应 MIME 的 76 列，按块编码避免复制整份附件。
	var input [57 * 512]byte
	var line [78]byte
	line[76], line[77] = '\r', '\n'
	for remaining := part.SizeBytes; remaining > 0; {
		data := input[:min(int64(len(input)), remaining)]
		if _, err := io.ReadFull(file, data); err != nil {
			return errAppleParts
		}
		remaining -= int64(len(data))
		for len(data) > 0 {
			n := min(57, len(data))
			base64.StdEncoding.Encode(line[:], data[:n])
			data = data[n:]
			size := base64.StdEncoding.EncodedLen(n)
			if len(data) > 0 || remaining > 0 {
				size += 2
			}
			if _, err = dst.Write(line[:size]); err != nil {
				return err
			}
		}
	}
	return nil
}
