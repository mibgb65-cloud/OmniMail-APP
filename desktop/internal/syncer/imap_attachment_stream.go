package syncer

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"strconv"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

var errIMAPPartMismatch = errors.New("服务器返回的附件分段与请求不符")

type storedIMAPAttachment struct {
	sha, path, preview string
	size               int64
	mailbox            string
	uid, uidValidity   uint32
}

func canFetchOriginalAfterPartError(err error) bool {
	var reply *imap.Error
	return errors.Is(err, errIMAPPartMismatch) || errors.As(err, &reply)
}

func fetchIMAPAttachmentPart(ctx context.Context, cli *imapclient.Client, blobs *storage.BlobStore,
	uid imap.UID, size int64, ref, filename string,
) (*storedIMAPAttachment, error) {
	nums := strings.Split(strings.TrimPrefix(ref, imapPartPrefix), ".")
	if len(nums) > 16 {
		return nil, errIMAPPartMismatch
	}
	path := make([]int, len(nums))
	for i, num := range nums {
		n, err := strconv.Atoi(num)
		if err != nil || n < 1 || n > 64 {
			return nil, errIMAPPartMismatch
		}
		path[i] = n
	}
	// 分两次读取可兼容任意 FETCH 字段顺序，同时避免缓存整份编码后的附件。
	var header bytes.Buffer
	mimeSection := &imap.FetchItemBodySection{Part: path, Specifier: imap.PartSpecifierMIME, Peek: true}
	if err := streamIMAPSection(ctx, cli, uid, mimeSection, imapControlCmdTimeout, 64<<10, func(r io.Reader) error {
		_, err := io.Copy(&header, r)
		return err
	}); err != nil {
		return nil, err
	}
	body := &imap.FetchItemBodySection{Part: path, Peek: true}
	var part storedIMAPAttachment
	sha, written, dstPath, err := blobs.WriteAttachment(func(w io.Writer) error {
		return streamIMAPSection(ctx, cli, uid, body, downloadTimeout(size), 200<<20, func(r io.Reader) error {
			var err error
			part.preview, err = decodeIMAPAttachment(w, io.MultiReader(bytes.NewReader(header.Bytes()), r), filename)
			return err
		})
	})
	if err != nil {
		return nil, err
	}
	part.sha, part.size, part.path = sha, written, dstPath
	return &part, nil
}

func decodeIMAPAttachment(dst io.Writer, raw io.Reader, filename string) (string, error) {
	reader, err := mail.CreateReader(raw)
	if err != nil && !message.IsUnknownCharset(err) {
		return "", errIMAPPartMismatch
	}
	part, err := reader.NextPart()
	if part == nil || (err != nil && !message.IsUnknownCharset(err)) {
		return "", errIMAPPartMismatch
	}
	header, ok := part.Header.(*mail.AttachmentHeader)
	if !ok {
		return "", errIMAPPartMismatch
	}
	name, _ := header.Filename()
	if name == "" {
		name = "attachment"
	}
	if mailproto.SanitizeFilename(name) != filename {
		return "", errIMAPPartMismatch
	}
	var body io.Reader = part.Body
	var preview string
	ct, _, _ := mime.ParseMediaType(header.Get("Content-Type"))
	ext, _ := mailproto.ClassifyAttachmentKind(filename, ct)
	if strings.HasPrefix(ct, "text/") || ext == "txt" || ext == "csv" || ext == "md" || ext == "json" {
		buf := bufio.NewReaderSize(body, 2048)
		sample, err := buf.Peek(2048)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		preview = string(sample)
		body = buf
	}
	const maxAttachmentBytes = 64 << 20
	written, err := io.Copy(dst, io.LimitReader(body, maxAttachmentBytes+1))
	if err != nil {
		return "", err
	}
	if written > maxAttachmentBytes {
		return "", apperr.New(apperr.CodeInvalidInput, "附件超过 64 MiB 下载上限")
	}
	return preview, nil
}
