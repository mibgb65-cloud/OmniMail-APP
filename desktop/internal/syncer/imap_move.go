package syncer

import (
	"database/sql"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/mailfolders"
)

func moveUIDs(db *sql.DB, c *imapclient.Client, account string, batch []queuedOp, set imap.UIDSet) (bool, error) {
	o := batch[0]
	if !mailfolders.IsStandardTarget(o.target) {
		if err := mailfolders.CheckTarget(db, account, o.target); err != nil {
			return false, err
		}
	}
	var dest string
	if err := db.QueryRow(`SELECT remote_name FROM remote_mailboxes WHERE account_id=? AND local_folder=? LIMIT 1`, account, o.target).Scan(&dest); err != nil {
		return false, err
	}
	if dest == o.mb {
		return false, nil
	}
	if c.Caps().Has(imap.CapMove) || c.Caps().Has(imap.CapIMAP4rev2) {
		data, err := c.Move(set, dest).Wait()
		if err != nil {
			return false, err
		}
		return false, bindMovedUIDs(db, account, dest, batch, data.UIDValidity, data.SourceUIDs, data.DestUIDs, false)
	}
	data, err := c.Copy(set, dest).Wait()
	if err != nil {
		return false, err
	}
	// 复制后将重试切为只清理源 UID，避免中途断线产生重复副本。
	return true, bindMovedUIDs(db, account, dest, batch, data.UIDValidity, data.SourceUIDs, data.DestUIDs, true)
}

// 只展开本批期望大小以内的服务器 UID 集合，避免异常区间造成超量分配。
func boundedUIDs(set imap.NumSet, limit int) []imap.UID {
	uids, ok := set.(imap.UIDSet)
	if !ok {
		return nil
	}
	var n uint64
	for _, r := range uids {
		if r.Start == 0 || r.Stop < r.Start {
			return nil
		}
		n += uint64(r.Stop-r.Start) + 1
		if n > uint64(limit) {
			return nil
		}
	}
	nums, _ := uids.Nums()
	return nums
}

func bindMovedUIDs(db *sql.DB, account, dest string, batch []queuedOp, validity uint32, source, target imap.NumSet, copied bool) error {
	src, dst := boundedUIDs(source, len(batch)), boundedUIDs(target, len(batch))
	mapping := map[imap.UID]imap.UID{}
	if len(src) == len(dst) && validity > 0 {
		for i, v := range src {
			mapping[v] = dst[i]
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	key := account + ":" + dest
	if len(mapping) > 0 {
		res, err := tx.Exec(`UPDATE remote_mailboxes SET uid_validity=? WHERE id=? AND uid_validity IN (0,?)`, validity, key, validity)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			mapping = nil
		}
	}
	for _, o := range batch {
		if err := rebindMovedMessage(tx, account, dest, o, mapping[o.uid]); err != nil {
			return err
		}
	}
	if copied {
		_, err = tx.Exec(`UPDATE imap_op_queue SET op_type='move_cleanup', retry_count=0, last_error='' WHERE id IN(SELECT value FROM json_each(?))`, queueIDs(batch))
	} else {
		_, err = tx.Exec(`DELETE FROM imap_op_queue WHERE id IN(SELECT value FROM json_each(?))`, queueIDs(batch))
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// 没有 COPYUID 时先解除旧绑定，等待目标同步按邮件标识认领。
func rebindMovedMessage(tx *sql.Tx, account, dest string, o queuedOp, uid imap.UID) error {
	if _, err := tx.Exec(`UPDATE messages SET remote_mailbox_id=?,remote_uid=?
 WHERE id=(SELECT message_id FROM imap_op_queue WHERE id=?) AND account_id=? AND remote_mailbox_id=? AND remote_uid=?`,
		account+":"+dest, uid, o.id, account, account+":"+o.mb, o.uid); err != nil {
		return err
	}
	_, err := tx.Exec(`UPDATE imap_op_queue SET remote_mailbox=?,remote_uid=? WHERE id>? AND account_id=?
 AND message_id=(SELECT message_id FROM imap_op_queue WHERE id=?) AND remote_mailbox=? AND remote_uid=?`,
		dest, uid, o.id, account, o.id, o.mb, o.uid)
	return err
}
