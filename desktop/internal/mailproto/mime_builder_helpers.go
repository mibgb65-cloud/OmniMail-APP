package mailproto

import (
	"io"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"

	"omnimail/internal/apperr"
)

func buildMessageHeader(in BuildMessageInput, fromAddr, cleanMsgID string, toList, ccList []*mail.Address) mail.Header {
	var h mail.Header
	h.SetDate(time.Now())
	h.SetMessageID(cleanMsgID)
	h.SetAddressList("From", []*mail.Address{{Name: strings.TrimSpace(in.FromName), Address: fromAddr}})
	if rt := strings.TrimSpace(in.ReplyTo); rt != "" {
		if rtList := parseRecipientStrings([]string{rt}); len(rtList) > 0 {
			h.SetAddressList("Reply-To", rtList)
		}
	}
	if len(toList) > 0 {
		h.SetAddressList("To", toList)
	}
	if len(ccList) > 0 {
		h.SetAddressList("Cc", ccList)
	}
	// 注意：严禁调用 h.SetAddressList("Bcc", ...)，保障密送隐私安全！
	sub := strings.TrimSpace(in.Subject)
	if sub == "" {
		sub = "（无主题）"
	}
	h.SetSubject(sub)
	if irt := strings.Trim(strings.TrimSpace(in.InReplyTo), "<>"); irt != "" {
		h.SetMsgIDList("In-Reply-To", []string{irt})
	}
	if len(in.References) > 0 {
		cleanRefs := make([]string, 0, len(in.References))
		for _, r := range in.References {
			if cr := strings.Trim(strings.TrimSpace(r), "<>"); cr != "" {
				cleanRefs = append(cleanRefs, cr)
			}
		}
		if len(cleanRefs) > 0 {
			h.SetMsgIDList("References", cleanRefs)
		}
	}
	h.Set("X-Mailer", "OmniMail Desktop")
	for k, v := range in.ExtraHeaders {
		key := strings.TrimSpace(k)
		if key != "" && strings.TrimSpace(v) != "" && !strings.EqualFold(key, "Bcc") && !strings.EqualFold(key, "Resent-Bcc") {
			h.Set(key, v)
		}
	}
	return h
}

func writeRawAttachmentParts(parent *message.Writer, attachments []OutgoingAttachment, files []BuiltAttachment) error {
	var totalAttBytes int64
	for i, att := range attachments {
		reader, size, readErr := openOutgoingAttachment(att)
		if readErr != nil {
			return apperr.New(apperr.CodeInvalidInput, "无法读取本地附件文件："+filepath.Base(att.FilePath))
		}
		remaining := int64(50*1024*1024) - totalAttBytes
		if size > remaining {
			_ = reader.Close()
			return apperr.New(apperr.CodeInvalidInput, "单封邮件附件总大小超过 50 MB 上限")
		}
		fn := SanitizeFilename(att.Filename)
		if fn == "attachment.bin" && att.FilePath != "" {
			fn = SanitizeFilename(filepath.Base(att.FilePath))
		}
		if files != nil {
			files[i] = BuiltAttachment{Filename: fn, Ext: filepath.Ext(fn), RemoteSize: size}
		}
		mt := strings.TrimSpace(att.MimeType)
		if mt == "" {
			mt = mime.TypeByExtension(strings.ToLower(filepath.Ext(fn)))
		}
		if mt == "" {
			mt = "application/octet-stream"
		}
		var h message.Header
		h.SetContentType(mt, map[string]string{"name": fn})
		h.SetContentDisposition("attachment", map[string]string{"filename": fn})
		h.Set("Content-Transfer-Encoding", "base64")
		pw, aErr := parent.CreatePart(h)
		if aErr != nil {
			_ = reader.Close()
			return aErr
		}
		copied, err := io.Copy(pw, &io.LimitedReader{R: reader, N: remaining + 1})
		if err != nil {
			_ = reader.Close()
			return err
		}
		_ = reader.Close()
		if copied > remaining {
			return apperr.New(apperr.CodeInvalidInput, "单封邮件附件总大小超过 50 MB 上限")
		}
		totalAttBytes += copied
		if files != nil {
			files[i].RemoteSize = copied
		}
		if err := pw.Close(); err != nil {
			return err
		}
	}
	return nil
}

func mergeEnvelopeRecipients(lists ...[]*mail.Address) []string {
	rcptMap := make(map[string]bool)
	var rcpts []string
	for _, list := range lists {
		for _, a := range list {
			addr := strings.ToLower(strings.TrimSpace(a.Address))
			if addr != "" && !rcptMap[addr] {
				rcptMap[addr] = true
				rcpts = append(rcpts, addr)
			}
		}
	}
	return rcpts
}

func parseRecipientStrings(items []string) []*mail.Address {
	return ParseValidRecipients(items)
}

func toEmailAddrSlice(in []*mail.Address) []EmailAddress {
	out := make([]EmailAddress, 0, len(in))
	for _, a := range in {
		out = append(out, EmailAddress{Name: a.Name, Email: a.Address})
	}
	return out
}
