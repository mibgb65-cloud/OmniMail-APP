package mailimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	stdmail "net/mail"
	"strings"
	"sync/atomic"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

var importMsgSeq atomic.Uint64

func prepareImportAttachments(
	blobs *storage.BlobStore,
	msgID, bodyHTML string,
	items []mailproto.ParsedAttachment,
) ([]preparedAttachment, []string, map[string]string, error) {
	cidMap := make(map[string]string)
	referencedCIDs := security.ExtractHTMLReferencedCIDs(bodyHTML)
	rows := make([]preparedAttachment, 0, len(items))
	var attNames []string
	for idx, a := range items {
		aid := fmt.Sprintf("%s-att-%d", msgID, idx+1)
		st := "remote"
		var sha, dstPath string
		sz := int64(len(a.Data))
		if sz > 50*1024*1024 {
			st = "oversized"
		} else if blobs != nil && len(a.Data) > 0 {
			s, n, p, err := blobs.PutAttachment(bytes.NewReader(a.Data))
			if err != nil {
				return nil, nil, nil, apperr.New(apperr.CodeInternal, "保存本地附件失败")
			}
			st, sha, sz, dstPath = "ready", s, n, p
		}
		normCID := security.NormalizeContentID(a.ContentID)
		if normCID != "" {
			cidMap[normCID] = aid
		}
		isInline := a.IsInline || (normCID != "" && referencedCIDs[normCID])
		inl := 0
		if isInline {
			inl = 1
		} else {
			attNames = append(attNames, a.Filename)
		}
		rows = append(rows, preparedAttachment{
			id: aid, partID: a.PartID, fn: a.Filename, ext: a.Ext, mime: a.MimeType,
			cid: normCID, kind: a.Kind, status: st, sha: sha, path: dstPath,
			prev: a.PreviewText, inlineInt: inl, size: sz,
		})
	}
	return rows, attNames, cidMap, nil
}

func resolveImportTimestamps(parsed *mailproto.ParsedEmail, fallbackModTime time.Time) (int64, int64) {
	hasDateHeader := false
	if parsed != nil && parsed.RawHeaders != "" {
		if vals := mailproto.ExtractRawHeaderValues(parsed.RawHeaders, "Date"); len(vals) > 0 {
			if dt, err := parseTolerantMailDate(vals[0]); err == nil && !dt.IsZero() {
				parsed.SentAt = dt
				hasDateHeader = true
			}
		}
		if !hasDateHeader {
			if recvVals := mailproto.ExtractRawHeaderValues(parsed.RawHeaders, "Received"); len(recvVals) > 0 {
				if dt, ok := parseReceivedHeaderDate(recvVals[0]); ok {
					parsed.SentAt = dt
					hasDateHeader = true
				}
			}
		}
	}
	if !hasDateHeader && !fallbackModTime.IsZero() {
		parsed.SentAt = fallbackModTime
	}
	ts := parsed.SentAt.UnixMilli()
	if ts <= 0 {
		ts = time.Now().UnixMilli()
	}
	return ts, ts
}

func parseTolerantMailDate(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if dt, err := stdmail.ParseDate(s); err == nil {
		return dt, nil
	}
	layouts := []string{
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05",
		"2006/01/02 15:04:05",
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"2 Jan 2006 15:04:05 -0700",
		time.RFC1123Z,
		time.RFC1123,
	}
	for _, layout := range layouts {
		if dt, err := time.Parse(layout, s); err == nil {
			return dt, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析日期")
}

func parseReceivedHeaderDate(received string) (time.Time, bool) {
	idx := strings.LastIndex(received, ";")
	if idx < 0 || idx >= len(received)-1 {
		return time.Time{}, false
	}
	dt, err := parseTolerantMailDate(received[idx+1:])
	if err != nil || dt.IsZero() {
		return time.Time{}, false
	}
	return dt, true
}

func deriveImportMsgID(accountID, rfcID, rawSHA string) string {
	seed := fmt.Sprintf("imp|%s|%s|%s|%d|%d", accountID, rfcID, rawSHA, time.Now().UnixNano(), importMsgSeq.Add(1))
	sum := sha256.Sum256([]byte(seed))
	return "msg-" + hex.EncodeToString(sum[:10])
}
