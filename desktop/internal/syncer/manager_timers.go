package syncer

import (
	"context"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/search"
)

func (m *Manager) restartTimersUnlocked() {
	if m.pollCancel != nil {
		m.pollCancel()
	}
	if m.sess == nil {
		return
	}
	ctx, cancel := context.WithCancel(m.sess.Ctx)
	m.pollCancel = cancel
	pollDur := time.Duration(m.pollMinutes) * time.Minute
	db := m.sess.DB

	go func() {
		pollTick := time.NewTicker(pollDur)
		snoozeTick := time.NewTicker(30 * time.Second)
		defer pollTick.Stop()
		defer snoozeTick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-pollTick.C:
				_ = m.triggerSyncWithSource("", "poll")
				m.notifyTrayUnread()
			case <-snoozeTick.C:
				if woke := wakeDueSnoozed(db); len(woke) > 0 && m.bus != nil {
					counts, _ := search.GetFolderCounts(db, "")
					m.bus.Emit(events.MailDelta, events.MailDeltaPayload{UpdatedIDs: woke, FolderCounts: counts.Counts})
					m.notifyTrayUnread()
				}
			}
		}
	}()
}
