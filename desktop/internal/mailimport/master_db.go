package mailimport

import (
	"context"
	"fmt"

	"omnimail/internal/mailimport/foxindex"
	"omnimail/internal/mailimport/mailmaster"
)

func produceMasterDB(ctx context.Context, file DiscoveredFile, out chan<- rawWorkItem, hints *foxindex.FolderHints) {
	err := mailmaster.Walk(ctx, file.Cache, MaxSingleMessageBytes, func(item mailmaster.Item) {
		if item.Err == nil && !item.Deleted {
			hints.Remember(item.UID, item.Validity, item.MessageID, item.OriginalFolder)
		}
		if item.When.IsZero() {
			item.When = file.ModTime
		}
		work := rawWorkItem{
			sourceLabel: fmt.Sprintf("邮件 %d", item.ID), subdir: item.Label, raw: item.Raw, readErr: item.Err, modTime: item.When,
			flags: localFlags{known: true, read: item.Read, starred: item.Starred, removed: item.Deleted, incomplete: item.Incomplete},
		}
		if item.MissingBody {
			work.missingID = item.MessageID
		}
		sendWork(ctx, out, work)
	})
	sendWork(ctx, out, rawWorkItem{sourceLabel: "网易邮箱大师", fileDone: true, fileBytes: file.TotalSize(), readErr: err})
}
