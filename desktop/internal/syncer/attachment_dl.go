package syncer

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/search"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func DownloadAttachment(
	ctx context.Context,
	db *sql.DB,
	vault *security.Vault,
	blobs *storage.BlobStore,
	tm *oauth.TokenManager,
	bus *events.Bus,
	attachmentID string,
	cacheLimitBytes int64,
) (search.AttachmentDTO, error) {
	var msgID, fn, ext, kind, status, blobSHA, prevTxt, accID, rawBlobSHA string
	var remoteBlobID, mimeType, protocol, partID, contentID string
	var sizeBytes int64
	var remoteUID uint32

	err := db.QueryRowContext(ctx, `
		SELECT a.message_id, a.filename, a.ext, a.size_bytes, a.kind, a.status, a.blob_sha256, a.preview_text,
		       m.account_id, m.remote_uid, m.raw_blob_sha256,
		       a.remote_blob_id, a.mime_type, acc.protocol,a.part_id,a.content_id
		FROM attachments a
		JOIN messages m ON m.id = a.message_id
		JOIN accounts acc ON acc.id = m.account_id
		WHERE a.id = ?
	`, attachmentID).Scan(&msgID, &fn, &ext, &sizeBytes, &kind, &status, &blobSHA, &prevTxt, &accID, &remoteUID, &rawBlobSHA,
		&remoteBlobID, &mimeType, &protocol, &partID, &contentID)
	if err != nil {
		return search.AttachmentDTO{}, apperr.New(apperr.CodeNotFound, "未找到指定附件记录")
	}

	nowMs := time.Now().UnixMilli()
	if status == "ready" && blobSHA != "" {
		if p, pathErr := blobs.AttachmentPath(blobSHA); pathErr == nil {
			if _, statErr := os.Stat(p); statErr == nil {
				_, _ = db.Exec(`UPDATE attachments SET last_access_at=? WHERE id=?`, nowMs, attachmentID)
				return buildAttDTO(attachmentID, fn, ext, kind, "ready", prevTxt, sizeBytes), nil
			}
		}
	}

	emitAttProgress(bus, attachmentID, "downloading", 15, 0, sizeBytes)
	if protocol == "jmap" && remoteBlobID != "" {
		item := buildAttDTO(attachmentID, fn, ext, kind, "remote", prevTxt, sizeBytes)
		result, err := downloadJMAPAttachment(ctx, db, vault, blobs, bus, item, accID, remoteBlobID, mimeType, cacheLimitBytes)
		if err != nil {
			emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
		}
		return result, err
	}

	var rawEML []byte
	if rawBlobSHA != "" {
		rawEML, _ = blobs.GetRawEML(rawBlobSHA)
	}
	var part *storedIMAPAttachment
	if len(rawEML) == 0 && remoteUID > 0 {
		emitAttProgress(bus, attachmentID, "downloading", 45, 0, sizeBytes)
		rawEML, part, err = downloadIMAPData(ctx, db, vault, blobs, tm, msgID, remoteBlobID, fn)
		if err != nil {
			emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
			return search.AttachmentDTO{}, err
		}
	}
	if part == nil {
		parsed, parseErr := mailproto.ParseRawMessage(rawEML)
		if parseErr != nil {
			emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
			return search.AttachmentDTO{}, parseErr
		}
		target, matchErr := matchMessageAttachment(parsed.Attachments, partID, contentID, fn)
		if matchErr != nil {
			emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
			return search.AttachmentDTO{}, matchErr
		}
		if err := ctx.Err(); err != nil {
			return search.AttachmentDTO{}, err
		}
		sha, written, dstPath, err := blobs.PutAttachment(bytes.NewReader(target.Data))
		if err != nil {
			emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
			return search.AttachmentDTO{}, err
		}
		part = &storedIMAPAttachment{sha: sha, path: dstPath, size: written, preview: target.PreviewText}
	}
	if err := ctx.Err(); err != nil {
		return search.AttachmentDTO{}, err
	}
	if prevTxt == "" {
		prevTxt = part.preview
	}

	result, err := db.ExecContext(ctx, `UPDATE attachments SET status='ready', blob_sha256=?, size_bytes=?, local_path=?, preview_text=?, last_access_at=?
		WHERE id=? AND message_id=? AND remote_blob_id=? AND (?='' OR EXISTS (
			SELECT 1 FROM messages m JOIN remote_mailboxes b ON b.id=m.remote_mailbox_id
			WHERE m.id=attachments.message_id AND m.remote_mailbox_id=? AND m.remote_uid=? AND b.uid_validity=?
		))`, part.sha, part.size, part.path, prevTxt, nowMs, attachmentID, msgID, remoteBlobID,
		part.mailbox, part.mailbox, part.uid, part.uidValidity)
	if err != nil {
		emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
		return search.AttachmentDTO{}, err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		emitAttProgress(bus, attachmentID, "failed", 0, 0, sizeBytes)
		return search.AttachmentDTO{}, apperr.New(apperr.CodeNotFound, "附件记录已变化，请重试")
	}
	_, _ = blobs.EnforceAttachmentLimit(db, cacheLimitBytes)
	emitAttProgress(bus, attachmentID, "ready", 100, part.size, part.size)
	return buildAttDTO(attachmentID, fn, ext, kind, "ready", prevTxt, part.size), nil
}

func emitAttProgress(bus *events.Bus, id, status string, pct int, dl, total int64) {
	if bus != nil {
		bus.Emit(events.AttachmentProgress, events.AttachmentProgressPayload{
			AttachmentID: id, Status: status, Progress: pct, DownloadedBytes: dl, TotalBytes: total,
		})
	}
}

func buildAttDTO(id, fn, ext, kind, status, preview string, size int64) search.AttachmentDTO {
	sizeTxt := fmt.Sprintf("%d B", size)
	if size >= 1024*1024 {
		sizeTxt = fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	} else if size >= 1024 {
		sizeTxt = fmt.Sprintf("%d KB", (size+512)/1024)
	}
	return search.AttachmentDTO{
		ID: id, Name: fn, Ext: ext, SizeBytes: size, SizeText: sizeTxt,
		Kind: kind, Status: status, Progress: 100, PreviewSummary: preview,
		PreviewURL: "/omnimail-attachment/" + url.PathEscape(id),
	}
}
