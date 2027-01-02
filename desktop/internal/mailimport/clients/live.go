package clients

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"strings"
)

// Windows Live Mail 每个账户目录有一份 .oeaccount，只读取发信邮箱字段。
func liveAddress(dir, name string) string {
	f, err := os.OpenInRoot(dir, name)
	if err != nil {
		return ""
	}
	defer f.Close()
	const limit = 512 << 10
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return ""
	}
	data = decodeConfig(data)
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = func(charset string, in io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "utf-16") || strings.EqualFold(charset, "utf-16le") {
			return in, nil
		}
		return nil, os.ErrInvalid
	}
	var found string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return found
		}
		if err != nil {
			return ""
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "SMTP_Email_Address" {
			continue
		}
		var address string
		if decoder.DecodeElement(&address, &start) != nil {
			return ""
		}
		email := addressFromName(address)
		if found != "" && found != email {
			return ""
		}
		found = email
	}
}
