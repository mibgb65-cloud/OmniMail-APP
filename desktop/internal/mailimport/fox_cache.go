package mailimport

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"io"
	"net/mail"
	"os"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport/clients"
)

var errFoxCache = apperr.New(apperr.CodeInvalidInput, "暂时无法读取这封 Foxmail 邮件")

// 先按 7.2 加密格式读取 Mails 原件，再兼容明文、gzip 与 zlib 邮件。
func readFoxCache(file *os.File, keyFile *clients.File) ([]byte, error) {
	if raw, err := readFoxCipher(file, keyFile); raw != nil || err != nil {
		return raw, err
	}
	for _, offset := range []int64{0, 512} {
		reader := bufio.NewReader(io.NewSectionReader(file, offset, MaxSingleMessageBytes+1))
		prefix, err := reader.Peek(2)
		if err != nil {
			continue
		}
		var data io.Reader = reader
		var zip io.ReadCloser
		switch {
		case prefix[0] == 0x1f && prefix[1] == 0x8b:
			zip, err = gzip.NewReader(reader)
		case prefix[0] == 0x78 && (int(prefix[0])*256+int(prefix[1]))%31 == 0:
			zip, err = zlib.NewReader(reader)
		default:
			line, _ := reader.Peek(256)
			if !bytes.Contains(line, []byte(":")) || bytes.IndexByte(line, 0) >= 0 {
				continue
			}
		}
		if err != nil {
			continue
		}
		if zip != nil {
			data = zip
		}
		raw, err := io.ReadAll(io.LimitReader(data, MaxSingleMessageBytes+1))
		if zip != nil {
			zip.Close()
		}
		if len(raw) > MaxSingleMessageBytes {
			return nil, errMBOXMessageTooLarge
		}
		if err != nil {
			continue
		}
		if validCachedMail(raw) {
			return raw, nil
		}
	}
	return nil, errFoxCache
}

func validCachedMail(raw []byte) bool {
	head := raw[:min(len(raw), 1<<20)]
	cut := bytes.Index(head, []byte("\r\n\r\n"))
	if cut < 0 {
		cut = bytes.Index(head, []byte("\n\n"))
	}
	if cut < 0 || bytes.IndexByte(head[:cut], 0) >= 0 || len(bytes.TrimSpace(raw[cut:])) == 0 {
		return false
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return false
	}
	return msg.Header.Get("From") != "" && (msg.Header.Get("Message-ID") != "" || msg.Header.Get("Date") != "" || msg.Header.Get("To") != "")
}
