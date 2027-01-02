package mailproto

import (
	"errors"
	"io"
	"mime"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/emersion/go-message/mail"
)

func consumePart(p *mail.Part, idx int, out *ParsedEmail, strict bool) error {
	const maxPart = 64 << 20
	data, err := io.ReadAll(io.LimitReader(p.Body, maxPart+1))
	if len(data) > maxPart {
		data = data[:maxPart]
		err = io.ErrShortBuffer
	}
	ct, ctParams, typeErr := mime.ParseMediaType(p.Header.Get("Content-Type"))
	if typeErr != nil && p.Header.Get("Content-Type") != "" {
		err = typeErr
	}
	ctLower := strings.ToLower(strings.TrimSpace(ct))
	cid := strings.Trim(strings.TrimSpace(p.Header.Get("Content-ID")), "<>")

	switch hdr := p.Header.(type) {
	case *mail.InlineHeader:
		if strict && (ctLower == "" || strings.HasPrefix(ctLower, "text/")) && !validPartText(data, ctParams["charset"]) {
			err = errors.New("无法确认邮件的文字编码")
		}
		_, cdParams, _ := hdr.ContentDisposition()
		inlineName := firstNonEmptyInlineName(cdParams["filename"], ctParams["name"])
		switch {
		case (ctLower == "text/plain" || (ctLower == "" && cid == "")) && (cid == "" || inlineName == ""):
			if out.BodyText != "" {
				out.BodyText += "\n"
			}
			out.BodyText += string(data)
		case ctLower == "text/html" && (cid == "" || inlineName == ""):
			out.BodyHTML += string(data)
		case ctLower == "text/calendar":
			if out.RawICS == "" {
				out.RawICS = string(data)
				out.ICSFilename = "invite.ics"
			}
		case cid != "" || inlineName != "" || ctLower != "" && !strings.HasPrefix(ctLower, "text/"):
			// 部分邮件以 inline 方式发送整份 PDF。保留可单独打开的文件，图片仍可按 CID 嵌入正文。
			embedded := cid != "" && strings.HasPrefix(ctLower, "image/")
			appendParsedAttachment(out, idx, inlineName, ctLower, cid, embedded, data)
		}
	case *mail.AttachmentHeader:
		rawName, _ := hdr.Filename()
		if rawName == "" {
			rawName = "attachment"
		}
		appendParsedAttachment(out, idx, rawName, ctLower, cid, false, data)
	}
	return err
}

func appendParsedAttachment(out *ParsedEmail, idx int, name, ct, cid string, inline bool, data []byte) {
	fn := SanitizeFilename(name)
	ext, kind := ClassifyAttachmentKind(fn, ct)
	if kind == "ics" && out.RawICS == "" {
		out.RawICS = string(data)
		out.ICSFilename = fn
	}
	preview := ""
	if !inline && (strings.HasPrefix(ct, "text/") || ext == "txt" || ext == "csv" || ext == "md" || ext == "json") {
		preview = string(data[:min(len(data), 2048)])
	}
	out.Attachments = append(out.Attachments, ParsedAttachment{
		PartID: strconv.Itoa(idx), Filename: fn, Ext: ext, MimeType: ct,
		ContentID: cid, IsInline: inline, Kind: kind, PreviewText: preview, Data: data,
	})
}

func validPartText(data []byte, charset string) bool {
	switch label := strings.ToLower(strings.TrimSpace(charset)); label {
	case "", "utf-8", "utf8", "us-ascii", "ascii":
		return utf8.Valid(data)
	default:
		return lookupEncoding(label) != nil && utf8.Valid(data)
	}
}
