package syncer

import (
	"context"
	"database/sql"
	"io"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/search"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

const maxJMAPAttachmentBytes = 50 << 20

func downloadJMAPAttachment(ctx context.Context, db *sql.DB, vault *security.Vault, blobs *storage.BlobStore, bus *events.Bus,
	item search.AttachmentDTO, accountID, blobID, mimeType string, cacheLimit int64) (search.AttachmentDTO, error) {
	acc, err := accounts.GetByID(db, vault, accountID)
	if err != nil {
		return search.AttachmentDTO{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	client, err := accounts.OpenJMAP(ctx, db, vault, acc)
	if err != nil {
		return search.AttachmentDTO{}, err
	}
	defer client.Close()
	body, total, err := client.DownloadBlob(ctx, client.AccountID(), blobID, item.Name, mimeType)
	if err != nil {
		return search.AttachmentDTO{}, err
	}
	defer body.Close()
	if total > maxJMAPAttachmentBytes {
		return search.AttachmentDTO{}, oversizedJMAPAttachment()
	}
	r := &attachmentProgressReader{source: body, total: total, id: item.ID, bus: bus}
	sha, size, path, err := blobs.PutAttachment(r)
	if err != nil {
		return search.AttachmentDTO{}, err
	}
	if _, err := db.ExecContext(ctx, `UPDATE attachments SET status='ready',blob_sha256=?,size_bytes=?,local_path=?,last_access_at=? WHERE id=?`,
		sha, size, path, time.Now().UnixMilli(), item.ID); err != nil {
		return search.AttachmentDTO{}, err
	}
	_, _ = blobs.EnforceAttachmentLimit(db, cacheLimit)
	emitAttProgress(bus, item.ID, "ready", 100, size, size)
	return buildAttDTO(item.ID, item.Name, item.Ext, item.Kind, "ready", item.PreviewSummary, size), nil
}

func oversizedJMAPAttachment() error {
	return apperr.New(apperr.CodeInvalidInput, "JMAP 附件超过 50 MiB 下载上限")
}

type attachmentProgressReader struct {
	source   io.Reader
	size     int64
	total    int64
	lastEmit time.Time
	id       string
	bus      *events.Bus
}

func (r *attachmentProgressReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	r.size += int64(n)
	if r.size > maxJMAPAttachmentBytes {
		return 0, oversizedJMAPAttachment()
	}
	if time.Since(r.lastEmit) >= 100*time.Millisecond {
		progress := 15
		if r.total > 0 {
			progress = min(99, int(100*r.size/r.total))
		}
		emitAttProgress(r.bus, r.id, "downloading", progress, r.size, max(r.total, 0))
		r.lastEmit = time.Now()
	}
	return n, err
}
