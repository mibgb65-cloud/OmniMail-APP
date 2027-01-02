package mailmaster

import (
	"bytes"
	"compress/zlib"
	"context"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

var errBody = apperr.New(apperr.CodeInvalidInput, "无法读取邮件正文")
var errMissingBody = apperr.New(apperr.CodeInvalidInput, "这台电脑上没有邮件正文")

func (s *store) content(ctx context.Context, id, maxBytes int64) (mailproto.BuildMessageInput, error) {
	var msg mailproto.BuildMessageInput
	column := "''"
	if s.hasCharset {
		column = "coalesce(Charset,'')"
	}
	query := "SELECT ContentType,CAST(OrigBody AS BLOB),coalesce(CompressType,0)," + column + " FROM MailContent WHERE MailId=? ORDER BY LocalId LIMIT 65"
	rows, err := s.body.QueryContext(ctx, query, id)
	if err != nil {
		return msg, errBody
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
		var data []byte
		var kind, compression int
		var enc string
		if err = rows.Scan(&kind, &data, &compression, &enc); err != nil || count > 64 {
			return msg, errBody
		}
		if len(data) == 0 {
			continue
		}
		text, err := decode(data, compression, enc, maxBytes)
		if err != nil {
			return msg, err
		}
		maxBytes -= int64(len(text))
		if kind == 2 && strings.HasPrefix(strings.TrimSpace(text), "BEGIN:VCALENDAR") {
			msg.CalendarICS = text
			msg.CalendarMethod = calendarMethod(text)
		} else if kind == 1 || strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), "<html") {
			msg.BodyHTML += text
		} else {
			msg.BodyText += text
		}
	}
	if rows.Err() != nil {
		return msg, errBody
	}
	if msg.BodyText == "" && msg.BodyHTML == "" && msg.CalendarICS == "" {
		return msg, errMissingBody
	}
	return msg, nil
}

func calendarMethod(text string) string {
	for line := range strings.SplitSeq(text, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "METHOD:"); ok {
			switch value {
			case "REQUEST", "REPLY", "CANCEL", "PUBLISH", "ADD", "REFRESH", "COUNTER", "DECLINECOUNTER":
				return value
			}
		}
	}
	return "PUBLISH"
}

func decode(data []byte, compression int, encoding string, limit int64) (string, error) {
	var reader io.Reader = bytes.NewReader(data)
	switch compression {
	case 0:
	case 1:
		r, err := zlib.NewReader(reader)
		if err != nil {
			return "", errBody
		}
		defer r.Close()
		reader = r
	default:
		return "", errBody
	}
	body, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil || int64(len(body)) > limit {
		return "", errBody
	}
	if !utf8.Valid(body) {
		decoder, err := charset.NewReaderLabel(encoding, bytes.NewReader(body))
		if err != nil {
			return "", errBody
		}
		body, err = io.ReadAll(io.LimitReader(decoder, limit+1))
		if err != nil || int64(len(body)) > limit {
			return "", errBody
		}
	}
	return string(body), nil
}
