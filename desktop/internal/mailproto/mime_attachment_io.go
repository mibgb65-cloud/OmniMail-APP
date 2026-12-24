package mailproto

import (
	"bytes"
	"encoding/base64"
	"io"
	"os"
	"path/filepath"
)

func openOutgoingAttachment(att OutgoingAttachment) (io.ReadCloser, int64, error) {
	if len(att.Data) > 0 || att.FilePath == "" {
		return io.NopCloser(bytes.NewReader(att.Data)), int64(len(att.Data)), nil
	}
	file, err := os.Open(filepath.Clean(att.FilePath))
	if err != nil {
		return nil, 0, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, 0, err
	}
	return file, info.Size(), nil
}

func estimateOutgoingMessageCapacity(in BuildMessageInput) int {
	const (
		maxHint            = int64(80 << 20)
		maxAttachmentBytes = int64(50 << 20)
	)
	hint := int64(len(in.BodyText) + len(in.BodyHTML) + len(in.CalendarICS) + 8192)
	var attachmentBytes int64
	for _, att := range in.Attachments {
		size := attachmentInputSize(att)
		if size < 0 || size > maxAttachmentBytes-attachmentBytes {
			return int(min(hint, maxHint))
		}
		attachmentBytes += size
		hint = addOutgoingCapacityHint(hint, encodedAttachmentHint(size), maxHint)
	}
	for _, image := range in.InlineImages {
		hint = addOutgoingCapacityHint(hint, encodedAttachmentHint(int64(len(image.Data))), maxHint)
	}
	return int(hint)
}

func addOutgoingCapacityHint(current, extra, limit int64) int64 {
	if current >= limit || extra >= limit-current {
		return limit
	}
	return current + extra
}

func attachmentInputSize(att OutgoingAttachment) int64 {
	if len(att.Data) > 0 || att.FilePath == "" {
		return int64(len(att.Data))
	}
	info, err := os.Stat(filepath.Clean(att.FilePath))
	if err != nil || info.Size() < 0 {
		return 0
	}
	return info.Size()
}

func encodedAttachmentHint(size int64) int64 {
	if size <= 0 {
		return 0
	}
	if size > 50<<20 {
		return 80 << 20
	}
	encoded := int64(base64.StdEncoding.EncodedLen(int(size)))
	return encoded + encoded/76*2 + 2048
}
