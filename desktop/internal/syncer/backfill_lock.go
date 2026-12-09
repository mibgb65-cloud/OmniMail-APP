package syncer

import "context"

type backfillLock struct {
	token chan struct{}
	users int
}

func (m *Manager) lockBackfill(ctx context.Context, mailboxID string) (func(), error) {
	m.mu.Lock()
	if m.backfillLocks == nil {
		m.backfillLocks = make(map[string]*backfillLock)
	}
	lock := m.backfillLocks[mailboxID]
	if lock == nil {
		lock = &backfillLock{token: make(chan struct{}, 1)}
		m.backfillLocks[mailboxID] = lock
	}
	lock.users++
	m.mu.Unlock()

	releaseRef := func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		lock.users--
		if lock.users == 0 {
			delete(m.backfillLocks, mailboxID)
		}
	}
	select {
	case lock.token <- struct{}{}:
		unlock := func() {
			<-lock.token
			releaseRef()
		}
		if err := ctx.Err(); err != nil {
			unlock()
			return nil, err
		}
		return unlock, nil
	case <-ctx.Done():
		releaseRef()
		return nil, ctx.Err()
	}
}
