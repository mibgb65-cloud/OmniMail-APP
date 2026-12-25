package outbox

import (
	"database/sql"

	"omnimail/internal/events"
	"omnimail/internal/search"
)

func (s *Scheduler) notifyWake() {
	if s == nil || s.wakeCh == nil {
		return
	}
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func resolveJobID(db *sql.DB, id string) string {
	var jobID string
	if db.QueryRow(`SELECT id FROM outbox_jobs WHERE id=? OR message_id=? LIMIT 1`, id, id).Scan(&jobID) == nil && jobID != "" {
		return jobID
	}
	return id
}

func (s *Scheduler) emitOutboxAndDelta(db *sql.DB, accountID, jobID, state string, notBefore int64, lastErr string) {
	s.notifyWake()
	if s.bus == nil {
		return
	}
	s.bus.Emit(events.OutboxUpdated, events.OutboxUpdatedPayload{
		JobID: jobID, State: state, NotBeforeAt: notBefore, LastError: lastErr,
	})
	counts, _ := search.GetFolderCounts(db, "")
	s.bus.Emit(events.MailDelta, events.MailDeltaPayload{
		AccountID: accountID, FolderCounts: counts.Counts,
	})
}
