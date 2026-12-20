package backup

import (
	"context"
	"database/sql"
	"time"
)

// Exchange 在内存中按 UID 顺序处理分批读取的云端增量，出错时保留上一次完整进度。
type Exchange struct {
	cursor        SyncCursor
	key           []byte
	state         syncState
	queued        change
	pending       []byte
	validity, uid uint32
}

func BeginExchange(ctx context.Context, db *sql.DB, c SyncCursor, key []byte, validity uint32) (*Exchange, error) {
	if validity == 0 || c.Validity != 0 && c.Validity != validity {
		return nil, ErrSyncHistory
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	state, pending, err := loadState(tx, c)
	if err != nil {
		return nil, err
	}
	x := &Exchange{cursor: c, key: key, state: state, pending: pending, validity: validity, uid: c.UID}
	if len(pending) > 0 {
		x.queued, err = openChange(key, pending)
		if err != nil {
			return nil, err
		}
	}
	if x.state.Reading == nil {
		base := state.Cloud.clone()
		if len(pending) > 0 {
			if err = base.apply(x.queued, false); err != nil {
				return nil, err
			}
		}
		x.state.Reading = &readProgress{Baseline: base, Joining: c.UID == 0 && len(pending) == 0}
	}
	return x, nil
}
func (x *Exchange) After() uint32 { return x.uid }
func (x *Exchange) Receive(uid uint32, body []byte) error {
	if uid <= x.uid {
		return ErrSyncHistory
	}
	c, err := openChange(x.key, body)
	if err != nil {
		return err
	}
	if c.Parent != "" && !x.state.Applied[c.Parent] {
		return ErrSyncHistory
	}
	if !x.state.Applied[c.ID] {
		if err = x.state.Cloud.apply(c, false); err != nil {
			return err
		}
		x.state.Applied[c.ID] = true
		x.state.LastID = c.ID
	}
	if c.ID == x.queued.ID {
		x.pending = nil
	}
	x.uid = uid
	return nil
}

func (x *Exchange) Checkpoint(ctx context.Context, db *sql.DB) error {
	_, _, err := x.commit(ctx, db, true)
	return err
}

func (x *Exchange) Commit(ctx context.Context, db *sql.DB) ([]byte, bool, error) {
	return x.commit(ctx, db, false)
}

func (x *Exchange) commit(ctx context.Context, db *sql.DB, more bool) ([]byte, bool, error) {
	if x.uid == 0 && x.cursor.UID != 0 {
		return nil, false, ErrSyncHistory
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()
	var active bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM contact_sync s JOIN accounts a ON a.id=s.account_id
 WHERE generation=? AND validity=? AND last_uid=? AND s.mailbox=lower(trim(a.email)) AND a.protocol='imap')`, x.cursor.Generation, x.cursor.Validity, x.cursor.UID).Scan(&active)
	if err != nil || !active {
		return nil, false, ErrChanged
	}
	next := x.cursor
	next.Validity, next.UID = x.validity, x.uid
	if more {
		if err = saveState(tx, next, x.state, x.pending); err != nil {
			return nil, false, err
		}
		return nil, false, tx.Commit()
	}
	if !x.cursor.Dirty && x.uid == x.cursor.UID && x.validity == x.cursor.Validity && len(x.pending) == 0 {
		if _, err = tx.Exec("UPDATE contact_sync SET last_success=? WHERE slot=1", time.Now().UnixMilli()); err != nil {
			return nil, false, err
		}
		return nil, false, tx.Commit()
	}
	snap, err := snapshotInTx(ctx, tx)
	if err != nil {
		return nil, false, err
	}
	local := index(snap)
	if err = local.check(); err != nil {
		return nil, false, err
	}
	progress := x.state.Reading
	changes := difference(progress.Baseline, local)
	desired := x.state.Cloud.clone()
	if len(x.pending) > 0 {
		if err = desired.apply(x.queued, false); err != nil {
			return nil, false, err
		}
	}
	if err = desired.apply(changes, progress.Joining); err != nil {
		return nil, false, err
	}
	if len(x.pending) == 0 {
		x.pending, err = batch(x.key, x.state, desired, x.uid == 0)
		if err != nil {
			return nil, false, err
		}
	}
	delta := difference(local, desired)
	if err = writeChanges(tx, delta); err != nil {
		return nil, false, err
	}
	x.state.Reading = nil
	if err = saveState(tx, next, x.state, x.pending); err != nil {
		return nil, false, err
	}
	if err = tx.Commit(); err != nil {
		return nil, false, err
	}
	return x.pending, !delta.empty(), nil
}
