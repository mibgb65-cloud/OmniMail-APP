package syncer

import (
	"context"
	"io"
	"strings"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

func (s *jmapSync) cacheJMAPInlineImages(parsed *mailproto.ParsedEmail) {
	// 预取正文实际引用的少量图片，沿用本地 CID 加载，不让 WebView 直接连邮件服务器。
	if s.w.sess.Blobs == nil || parsed.BodyHTML == "" {
		return
	}
	referenced := security.ExtractHTMLReferencedCIDs(parsed.BodyHTML)
	if len(referenced) == 0 {
		return
	}
	const maxInline = 2 << 20
	budget := int64(6 << 20)
	ctx, cancel := context.WithTimeout(s.ctx, 6*time.Second)
	defer cancel()
	for i := range parsed.Attachments {
		att := &parsed.Attachments[i]
		if ctx.Err() != nil || budget <= 0 {
			break
		}
		if !strings.HasPrefix(att.MimeType, "image/") || !referenced[security.NormalizeContentID(att.ContentID)] ||
			att.RemoteSize > min(maxInline, budget) {
			continue
		}
		body, total, err := s.cli.DownloadBlob(ctx, s.cli.AccountID(), att.RemoteBlobID, att.Filename, att.MimeType)
		if err != nil {
			continue
		}
		limit := min(maxInline, budget)
		if total <= limit {
			data, err := io.ReadAll(io.LimitReader(body, limit+1))
			if err == nil && int64(len(data)) <= limit {
				att.Data = data
				budget -= int64(len(data))
			}
		}
		_ = body.Close()
	}
}
