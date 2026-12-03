package syncer

import (
	"database/sql"

	"omnimail/internal/events"
	"omnimail/internal/search"
)

type syncMessageChanges struct {
	updated, removed []string
}

func emitSyncMailDelta(bus *events.Bus, db *sql.DB, delta events.MailDeltaPayload) {
	if bus == nil || len(delta.AddedIDs)+len(delta.UpdatedIDs)+len(delta.RemovedIDs) == 0 {
		return
	}
	counts, _ := search.GetFolderCounts(db, "")
	delta.FolderCounts = counts.Counts
	bus.Emit(events.MailDelta, delta)
}
