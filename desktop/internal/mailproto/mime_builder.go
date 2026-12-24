package mailproto

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

type OutgoingAttachment struct {
	Filename string `json:"filename"`
	MimeType string `json:"mimeType,omitempty"`
	FilePath string `json:"filePath,omitempty"`
	Data     []byte `json:"-"`
}

type BuildMessageInput struct {
	FromName       string
	FromEmail      string
	ReplyTo        string
	To             []string
	Cc             []string
	Bcc            []string
	Subject        string
	BodyText       string
	BodyHTML       string
	CalendarICS    string
	CalendarMethod string
	InReplyTo      string
	References     []string
	ExtraHeaders   map[string]string
	Attachments    []OutgoingAttachment
	InlineImages   []InlineImage
}

// BuiltAttachment 记录实际写入 MIME 的文件名和字节数，避免发件后依赖草稿路径。
type BuiltAttachment struct {
	Filename, Ext string
	RemoteSize    int64
}

type BuiltMessage struct {
	Files              []BuiltAttachment
	RFCMessageID       string
	FromEnvelope       string
	EnvelopeRecipients []string
	RawBytes           []byte
	ToAddrs            []EmailAddress
	CcAddrs            []EmailAddress
	BccAddrs           []EmailAddress
}

// BuildRFC5322 构造标准 MIME 邮件字节流；BCC 严格仅进入 SMTP 信封列表，绝不写入邮件头。
func BuildRFC5322(in BuildMessageInput) (*BuiltMessage, error) {
	var buf bytes.Buffer
	built, err := WriteRFC5322(&buf, in)
	if err != nil {
		return nil, err
	}
	built.RawBytes = buf.Bytes()
	return built, nil
}

// WriteRFC5322 将 MIME 直接写入目标，返回信封和实际写入的附件元数据。
func WriteRFC5322(dst io.Writer, in BuildMessageInput) (*BuiltMessage, error) {
	fromAddr := strings.ToLower(strings.TrimSpace(in.FromEmail))
	if !strings.Contains(fromAddr, "@") {
		return nil, apperr.New(apperr.CodeInvalidInput, "发件人邮箱地址无效")
	}
	toList, ccList, bccList, err := ValidateOutgoingRecipients(in.To, in.Cc, in.Bcc)
	if err != nil {
		return nil, err
	}

	domain := fromAddr[strings.LastIndexByte(fromAddr, '@')+1:]
	rnd := make([]byte, 6)
	_, _ = rand.Read(rnd)
	cleanMsgID := fmt.Sprintf("omnimail.%d.%s@%s", time.Now().UnixMilli(), hex.EncodeToString(rnd), domain)

	h := buildMessageHeader(in, fromAddr, cleanMsgID, toList, ccList)
	if buf, ok := dst.(*bytes.Buffer); ok {
		buf.Grow(estimateOutgoingMessageCapacity(in))
	}
	files := make([]BuiltAttachment, len(in.Attachments))
	if err := writeMimeBodyHierarchy(dst, h, in, files); err != nil {
		return nil, err
	}

	return &BuiltMessage{
		Files:              files,
		RFCMessageID:       cleanMsgID,
		FromEnvelope:       fromAddr,
		EnvelopeRecipients: mergeEnvelopeRecipients(toList, ccList, bccList),
		ToAddrs:            toEmailAddrSlice(toList),
		CcAddrs:            toEmailAddrSlice(ccList),
		BccAddrs:           toEmailAddrSlice(bccList),
	}, nil
}

type InlineImage struct {
	AttachmentID string
	ContentID    string
	Filename     string
	MimeType     string
	Data         []byte
}

// rewriteInlineImageSources 将草稿中的 /omnimail-cid/{id} 替换为标准 cid:{contentId}，并仅返回实际被引用的内嵌图。
func rewriteInlineImageSources(bodyHTML string, images []InlineImage) (string, []InlineImage) {
	if strings.TrimSpace(bodyHTML) == "" || len(images) == 0 {
		return bodyHTML, nil
	}
	rewritten := bodyHTML
	used := make([]InlineImage, 0, len(images))
	seenCID := make(map[string]bool)
	for _, img := range images {
		if len(img.Data) == 0 {
			continue
		}
		cid := strings.Trim(strings.TrimSpace(img.ContentID), "<>")
		if cid == "" {
			continue
		}
		attID := strings.TrimSpace(img.AttachmentID)
		matched := false
		if attID != "" {
			rawRef := "/omnimail-cid/" + attID
			escRef := "/omnimail-cid/" + url.PathEscape(attID)
			if strings.Contains(rewritten, rawRef) {
				rewritten = strings.ReplaceAll(rewritten, rawRef, "cid:"+cid)
				matched = true
			}
			if escRef != rawRef && strings.Contains(rewritten, escRef) {
				rewritten = strings.ReplaceAll(rewritten, escRef, "cid:"+cid)
				matched = true
			}
		}
		if strings.Contains(rewritten, "cid:"+cid) {
			matched = true
		}
		if matched && !seenCID[cid] {
			seenCID[cid] = true
			cp := img
			cp.ContentID = cid
			used = append(used, cp)
		}
	}
	return fitInlineImages(rewritten, used), used
}
