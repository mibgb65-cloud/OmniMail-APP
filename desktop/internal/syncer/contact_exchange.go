package syncer

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/contacts/backup"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

const syncFolder = "OmniMail Contact Sync"
const syncMarker = "sync-v1"
const syncPageSize = 32

func SyncContacts(sess *profilemgr.Session, tm *oauth.TokenManager, cursor backup.SyncCursor, key []byte) (bool, error) {
	changed := false
	err := withFolderClient(sess, tm, cursor.Account, func(ctx context.Context, c *imapclient.Client) error {
		stop := context.AfterFunc(ctx, func() { _ = c.Close() })
		defer stop()
		var err error
		changed, err = exchangeContacts(ctx, c, sess.DB, cursor, key)
		return err
	})
	return changed, err
}

func openSyncFolder(c *imapclient.Client, cursor backup.SyncCursor) (*imap.SelectData, error) {
	if cursor.Validity == 0 {
		dirs, err := c.List("", syncFolder, nil).Collect()
		if err != nil {
			return nil, err
		}
		if len(dirs) == 0 {
			if err = c.Create(syncFolder, nil).Wait(); err != nil {
				return nil, err
			}
		}
	}
	return c.Select(syncFolder, &imap.SelectOptions{ReadOnly: true}).Wait()
}

func syncUIDs(c *imapclient.Client, after uint32) ([]imap.UID, error) {
	var ids imap.UIDSet
	ids.AddRange(imap.UID(after+1), 0)
	search := &imap.SearchCriteria{UID: []imap.UIDSet{ids}, Header: []imap.SearchCriteriaHeaderField{{Key: backupHeader, Value: syncMarker}}, NotFlag: []imap.Flag{imap.FlagDeleted}}
	found, err := c.UIDSearch(search, nil).Wait()
	if err != nil {
		return nil, err
	}
	uids := found.AllUIDs()
	slices.Sort(uids)
	return uids, nil
}

func exchangeContacts(ctx context.Context, c *imapclient.Client, db *sql.DB, cursor backup.SyncCursor, key []byte) (bool, error) {
	box, err := openSyncFolder(c, cursor)
	if err != nil {
		return false, err
	}
	if cursor.Validity != 0 && cursor.Validity != box.UIDValidity ||
		cursor.UID > 0 && (box.NumMessages == 0 || box.UIDNext != 0 && uint32(box.UIDNext) <= cursor.UID) {
		return false, backup.ErrSyncHistory
	}
	idle := cursor.UID != 0 && box.UIDNext != 0 && uint32(box.UIDNext) == cursor.UID+1
	if idle && !cursor.Dirty {
		return false, backup.MarkChecked(ctx, db, cursor)
	}
	x, err := backup.BeginExchange(ctx, db, cursor, key, box.UIDValidity)
	if err != nil {
		return false, err
	}
	if box.NumMessages > 0 && !idle {
		uids, err := syncUIDs(c, x.After())
		if err != nil {
			return false, err
		}
		if len(uids) == 0 && x.After() == 0 {
			return false, backup.ErrSyncHistory
		}
		started := time.Now()
		for i, uid := range uids {
			if uint32(uid) <= x.After() {
				continue
			}
			if i > 0 && (i >= syncPageSize || time.Since(started) >= 20*time.Second) {
				return false, x.Checkpoint(ctx, db)
			}
			if err = ctx.Err(); err != nil {
				return false, err
			}
			body, err := readContactMessage(c, uint32(uid), syncMarker)
			if err != nil {
				return false, err
			}
			if err = x.Receive(uint32(uid), body); err != nil {
				return false, err
			}
		}
	}
	pending, changed, err := x.Commit(ctx, db)
	if err != nil || len(pending) == 0 {
		return changed, err
	}
	var address string
	err = db.QueryRowContext(ctx, `SELECT a.email FROM accounts a JOIN contact_sync s ON s.account_id=a.id WHERE s.generation=?`, cursor.Generation).Scan(&address)
	if err != nil || !strings.EqualFold(strings.TrimSpace(address), cursor.Mailbox) {
		return changed, backup.ErrChanged
	}
	return changed, appendContactMessage(c, syncFolder, contactEnvelope(pending, syncMarker, syncFolder))
}
