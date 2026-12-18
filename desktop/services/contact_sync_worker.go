package services

import (
	"encoding/base64"
	"sync"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/contacts/backup"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

const contactSyncEvent = "omnimail:contacts:sync"

type contactAutoSync struct {
	operation  sync.Mutex
	mu         sync.Mutex
	session    *profilemgr.Session
	generation string
	busy       bool
	problem    string
	signal     chan struct{}
	bus        *events.Bus
	exchange   func(*profilemgr.Session, backup.SyncCursor, []byte) (bool, error)
}

func (a *contactAutoSync) reset(sess *profilemgr.Session, gen string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == sess {
		a.generation = gen
		a.busy = false
		a.problem = ""
	}
}
func (a *contactAutoSync) wake() {
	a.mu.Lock()
	defer a.mu.Unlock()
	select {
	case a.signal <- struct{}{}:
	default:
	}
}
func (a *contactAutoSync) OnSessionOpened(sess *profilemgr.Session) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if sess.Ctx.Err() != nil || a.session == sess {
		return
	}
	a.signal = make(chan struct{}, 1)
	a.session = sess
	a.generation = ""
	a.problem = ""
	a.busy = false
	go a.run(sess, a.signal, 3*time.Second, time.Minute)
}
func (a *contactAutoSync) OnSessionClosing(sess *profilemgr.Session) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == sess {
		a.session = nil
		a.signal = nil
	}
}
func (*contactAutoSync) OnSettingsChanged(*profilemgr.Session, config.AppSettings) {}

func (a *contactAutoSync) run(sess *profilemgr.Session, signal <-chan struct{}, interval, poll time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var next, retry time.Time
	for sess.Ctx.Err() == nil {
		c, err := backup.Cursor(sess.Ctx, sess.DB)
		if err == nil && c.Account != "" && time.Now().After(retry) && (c.Dirty || time.Now().After(next)) {
			err = a.step(sess, c)
			next = time.Now().Add(poll)
			if err != nil {
				retry = time.Now().Add(30 * time.Second)
			}
		}
		select {
		case <-sess.Ctx.Done():
			return
		case <-signal:
			next = time.Time{}
			retry = time.Time{}
		case <-ticker.C:
		}
	}
}

func (a *contactAutoSync) step(sess *profilemgr.Session, c backup.SyncCursor) error {
	a.operation.Lock()
	defer a.operation.Unlock()
	if err := sess.Ctx.Err(); err != nil {
		return err
	}
	a.mu.Lock()
	if a.session != sess {
		a.mu.Unlock()
		return backup.ErrChanged
	}
	a.mu.Unlock()
	current, err := backup.Cursor(sess.Ctx, sess.DB)
	if err != nil || current.Generation != c.Generation {
		return backup.ErrChanged
	}
	a.mu.Lock()
	a.generation = c.Generation
	a.busy = true
	a.mu.Unlock()
	secret, ok := sess.Vault.Get(syncSecret(c))
	key, err := base64.StdEncoding.DecodeString(secret)
	defer clear(key)
	changed := false
	if !ok || err != nil || len(key) != 32 {
		err = backup.ErrSyncPassword
	} else {
		changed, err = a.exchange(sess, current, key)
	}
	a.mu.Lock()
	if a.session == sess {
		a.problem = syncProblem(err)
		a.busy = false
	}
	a.mu.Unlock()
	if sess.Ctx.Err() == nil {
		a.bus.Emit(contactSyncEvent, map[string]any{"profileId": sess.Meta.ID, "changed": changed})
	}
	return err
}

func (s *ContactService) attachContactSync(mail *AccountService) {
	s.auto.bus = mail.bus
	s.auto.exchange = func(sess *profilemgr.Session, c backup.SyncCursor, key []byte) (bool, error) {
		return syncer.SyncContacts(sess, s.tokenMgr, c, key)
	}
	s.mgr.RegisterHook(&s.auto)
}
