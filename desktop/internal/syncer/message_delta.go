package syncer

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/search"
)

type syncMessageChanges struct {
	added, updated, removed []string
	onBatchAdded            func([]string)
}

func (w *SyncWorker) newIMAPCycleChanges(ctx context.Context) *syncMessageChanges {
	changes := &syncMessageChanges{}
	var last time.Time
	changes.onBatchAdded = func(ids []string) {
		if w.bus == nil || ctx.Err() != nil {
			return
		}
		changes.added = append(changes.added, ids...)
		// 首批直接可读，后续按工作台刷新窗口合并，收尾时再冲刷余量。
		if time.Since(last) >= 250*time.Millisecond {
			w.flushIMAPChanges(changes)
			last = time.Now()
		}
	}
	return changes
}

func (w *SyncWorker) flushIMAPChanges(changes *syncMessageChanges) {
	emitSyncMailDelta(w.bus, w.sess.DB, events.MailDeltaPayload{
		AccountID: w.accountID, AddedIDs: changes.added, UpdatedIDs: changes.updated, RemovedIDs: changes.removed,
	})
	changes.added, changes.updated, changes.removed = nil, nil, nil
}

func emitSyncMailDelta(bus *events.Bus, db *sql.DB, delta events.MailDeltaPayload) {
	if bus == nil || len(delta.AddedIDs)+len(delta.UpdatedIDs)+len(delta.RemovedIDs) == 0 {
		return
	}
	counts, _ := search.GetFolderCounts(db, "")
	delta.FolderCounts = counts.Counts
	bus.Emit(events.MailDelta, delta)
}
