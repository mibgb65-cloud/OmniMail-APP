package backup

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

var ErrChanged = errors.New("通讯录同步设置已更改")
var ErrSyncHistory = errors.New("通讯录同步目录已变化，请检查邮箱中的同步记录")

type SyncCursor struct {
	Account, Mailbox, Generation string
	Validity, UID                uint32
	LastSuccess                  int64
	Dirty                        bool
}

type syncState struct {
	Cloud   book
	Applied map[string]bool
	LastID  string
	Reading *readProgress `json:",omitempty"`
}

// 分页时只记录云端进度，保留读取前的本机基线，等最后一页才合并。
type readProgress struct {
	Baseline book
	Joining  bool
}

func Cursor(ctx context.Context, db *sql.DB) (SyncCursor, error) {
	var c SyncCursor
	err := db.QueryRowContext(ctx, `SELECT account_id,mailbox,generation,validity,last_uid,last_success,dirty FROM contact_sync WHERE slot=1`).Scan(&c.Account, &c.Mailbox, &c.Generation, &c.Validity, &c.UID, &c.LastSuccess, &c.Dirty)
	if err == sql.ErrNoRows {
		return c, nil
	}
	return c, err
}

// 切换邮箱后绝不能把上一个邮箱的进度和删除记录应用到新目录。
func StartSync(ctx context.Context, db *sql.DB, account, mailbox, generation string) error {
	res, err := db.ExecContext(ctx, `INSERT INTO contact_sync(slot,account_id,mailbox,generation)
 SELECT 1,id,lower(trim(email)),? FROM accounts WHERE id=? AND lower(trim(email))=? AND protocol='imap'`, generation, account, mailbox)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrChanged
	}
	return nil
}

func StopSync(ctx context.Context, db *sql.DB, c SyncCursor) error {
	_, err := db.ExecContext(ctx, "DELETE FROM contact_sync WHERE generation=?", c.Generation)
	return err
}

// 同一事务核对游标、当前联系人和未确认批次。网络读写始终在事务外。
func loadState(tx *sql.Tx, c SyncCursor) (syncState, []byte, error) {
	var data, pending []byte
	state := syncState{Cloud: emptyBook(), Applied: map[string]bool{}}
	err := tx.QueryRow(`SELECT state,pending FROM contact_sync s JOIN accounts a ON a.id=s.account_id
 WHERE s.generation=? AND s.last_uid=? AND s.validity=? AND lower(trim(a.email))=s.mailbox AND a.protocol='imap'`, c.Generation, c.UID, c.Validity).Scan(&data, &pending)
	if err != nil {
		return state, nil, ErrChanged
	}
	if len(data) > 0 {
		if err = json.Unmarshal(data, &state); err != nil {
			return state, nil, err
		}
	}
	return state, pending, nil
}

func saveState(tx *sql.Tx, c SyncCursor, state syncState, pending []byte) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	dirty := len(pending) > 0 || state.Reading != nil
	_, err = tx.Exec(`UPDATE contact_sync SET state=?,pending=?,dirty=?,validity=?,last_uid=?,
 last_success=CASE WHEN ? THEN last_success ELSE ? END WHERE generation=?`,
		raw, pending, dirty, c.Validity, c.UID, dirty, time.Now().UnixMilli(), c.Generation)
	return err
}

func batch(key []byte, state syncState, desired book, initial bool) ([]byte, error) {
	changes := difference(state.Cloud, desired)
	if changes.empty() && !initial {
		return nil, nil
	}
	changes.ID = rand.Text()
	changes.Parent = state.LastID
	return sealChange(key, changes)
}

// 空闲轮询只更新时间，避免每分钟重新解析整个通讯录。
func MarkChecked(ctx context.Context, db *sql.DB, c SyncCursor) error {
	res, err := db.ExecContext(ctx, `UPDATE contact_sync SET last_success=? WHERE generation=? AND validity=? AND last_uid=?
 AND EXISTS (SELECT 1 FROM accounts WHERE id=contact_sync.account_id AND lower(trim(email))=contact_sync.mailbox AND protocol='imap')`, time.Now().UnixMilli(), c.Generation, c.Validity, c.UID)
	if err != nil {
		return err
	}
	if count, err := res.RowsAffected(); err != nil || count != 1 {
		return ErrChanged
	}
	return nil
}
