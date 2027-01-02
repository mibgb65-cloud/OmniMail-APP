package mailimport

import (
	"context"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func runPrepareWorker(
	ctx context.Context,
	workCh <-chan rawWorkItem,
	prepCh chan<- preparedWork,
	blobs *storage.BlobStore,
	dedup *dedupIndex,
	opts prepareOptions,
) {
	for item := range workCh {
		if ctx.Err() != nil {
			return
		}
		if item.flags.partial {
			item.readErr = errPartialMessage
		}
		var out preparedWork
		switch {
		case item.flags.removed:
			out.fileDone, out.fileBytes = item.fileDone, item.fileBytes
		case item.missingID != "":
			out.missingID = item.missingID
			out.fileDone, out.fileBytes = item.fileDone, item.fileBytes
		case item.pst != nil && (item.pst.folder || item.pst.skip):
			out.msg.sourceLabel = item.sourceLabel
		case item.readErr != nil:
			out = preparedWork{
				msg:       preparedMessage{sourceLabel: item.sourceLabel, err: item.readErr},
				fileDone:  item.fileDone,
				fileBytes: item.fileBytes,
			}
		case item.pst != nil && dedup.hasLegacyPST(item.pst.key):
			out.msg = preparedMessage{sourceLabel: item.sourceLabel, isDuplicate: true}
			header := mailproto.ExtractRawHeaderBlock(item.raw)
			if ids := mailproto.ExtractRawHeaderValues(header, "Message-ID"); len(ids) == 1 {
				out.msg.rfcClean = mailproto.ArchiveMessageID(ids[0])
			}
		case item.raw == nil && item.fileDone:
			out = preparedWork{
				sourceLabel: item.sourceLabel,
				fileDone:    true,
				fileBytes:   item.fileBytes,
				markerOnly:  true,
			}
		default:
			label := item.subdir
			if label == "" {
				label = item.archiveLabel
			}
			opts.completeCopy = !item.flags.textOnly && !item.flags.incomplete
			opts.parsed = item.parsed
			pm := prepareRawMessage(blobs, dedup, opts, item.sourceLabel, item.raw, item.modTime, label)
			out = preparedWork{
				msg:       pm,
				fileDone:  item.fileDone,
				fileBytes: item.fileBytes,
			}
		}
		out.msg.pst = item.pst
		if item.pst != nil {
			out.msg.path = item.pst.path
		} else if opts.keepFolders {
			out.msg.path = importpath.Clean(item.subdir)
		}
		out.msg.flags = item.flags
		if !item.flags.received.IsZero() {
			out.msg.recvMs = item.flags.received.UnixMilli()
		}
		if item.pst != nil && !item.pst.received.IsZero() {
			out.msg.recvMs = item.pst.received.UnixMilli()
		}
		select {
		case prepCh <- out:
		case <-ctx.Done():
			return
		}
	}
}
