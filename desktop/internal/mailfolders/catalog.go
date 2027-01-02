package mailfolders

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailproto"
)

type Folder struct {
	HasLocalImports bool   `json:"hasLocalImports,omitempty"`
	LocalOnly       bool   `json:"localOnly,omitempty"`
	ID              string `json:"id"`
	AccountID       string `json:"accountId"`
	Path            string `json:"path"`
	Delimiter       string `json:"delimiter"`
	Selectable      bool   `json:"selectable"`
	CanCreate       bool   `json:"canCreate"`
	Present         bool   `json:"present"`
}

const prefix = "imap:"

func ID(account, name string) string {
	sum := sha256.Sum256([]byte(account + "\x00" + name))
	return prefix + hex.EncodeToString(sum[:16])
}

func IsCustom(id string) bool {
	if len(id) != len(prefix)+32 || !strings.HasPrefix(id, prefix) {
		return false
	}
	_, err := hex.DecodeString(id[len(prefix):])
	return err == nil && id == strings.ToLower(id)
}

func List(db *sql.DB) ([]Folder, error) {
	rows, err := db.Query(`SELECT m.local_folder,m.account_id,m.remote_name,f.delimiter,f.selectable,f.can_create,f.present,0,
 EXISTS(SELECT 1 FROM messages i JOIN pst_messages p ON p.message_id=i.id
 WHERE i.account_id=m.account_id AND i.folder=m.local_folder AND i.remote_uid=0 AND i.remote_mailbox_id='' AND i.remote_msg_id='' AND i.raw_blob_sha256<>'')
 FROM imap_folders f JOIN remote_mailboxes m ON m.id=f.mailbox_id
 WHERE m.local_folder LIKE 'imap:%' AND (f.present=1 OR EXISTS(SELECT 1 FROM messages WHERE folder=m.local_folder))
 UNION ALL
 SELECT p.id,p.account_id,p.path,'/',p.cloud_id='',p.cloud_id='',0,1,0 FROM pst_folders p
 WHERE p.cloud_id='' OR EXISTS(SELECT 1 FROM messages WHERE folder=p.id)
 ORDER BY 2,3 COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Folder{}
	for rows.Next() {
		var f Folder
		if err = rows.Scan(&f.ID, &f.AccountID, &f.Path, &f.Delimiter, &f.Selectable, &f.CanCreate, &f.Present, &f.LocalOnly, &f.HasLocalImports); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// Reconcile 只接受完整 LIST 结果。旧请求迟到时保留刚创建的目录与已有邮件。
func Reconcile(ctx context.Context, db *sql.DB, account string, boxes []mailproto.DiscoveredMailbox, started time.Time) error {
	return reconcile(ctx, db, account, boxes, started, nil)
}

// ReconcileWithUpdates 仅在目录变更事务提交后返回需要刷新的邮件。
func ReconcileWithUpdates(ctx context.Context, db *sql.DB, account string, boxes []mailproto.DiscoveredMailbox, started time.Time) ([]string, error) {
	var updated []string
	if err := reconcile(ctx, db, account, boxes, started, &updated); err != nil {
		return nil, err
	}
	return updated, nil
}

func reconcile(ctx context.Context, db *sql.DB, account string, boxes []mailproto.DiscoveredMailbox, started time.Time, updated *[]string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	byName, used, err := catalogIDs(tx, account)
	if err != nil {
		return err
	}
	stamp := started.UnixNano()
	if _, err = tx.ExecContext(ctx, `UPDATE imap_folders SET present=0, selectable=0, can_create=0,listed_at=?
 WHERE listed_at<? AND mailbox_id IN (SELECT id FROM remote_mailboxes WHERE account_id=?)`, stamp, stamp, account); err != nil {
		return err
	}
	for i, box := range boxes {
		if box.LocalFolder != "custom" {
			old := byName[box.RemoteName]
			if old != "" && IsStandardTarget(box.LocalFolder) && !box.NoSelect {
				if err := promoteSpecialFolder(tx, account, box, old, stamp, updated); err != nil {
					return err
				}
			}
			continue
		}
		folder := byName[box.RemoteName]
		if !box.NoSelect {
			folder, err = adoptLocal(tx, account, box.RemoteName, box.Delimiter, folder)
			if err != nil {
				return err
			}
		}
		if folder == "" {
			folder = ID(account, box.RemoteName)
			// 重命名后旧路径可以再次创建，不能复用仍被其他目录引用的标识。
			if used[folder] {
				folder = ID(account, box.RemoteName+started.String())
			}
		}
		used[folder] = true
		byName[box.RemoteName] = folder
		boxes[i].LocalFolder = folder
		if err = saveMailbox(ctx, tx, account, box, folder, started); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func catalogIDs(tx *sql.Tx, account string) (map[string]string, map[string]bool, error) {
	rows, err := tx.Query(`SELECT remote_name,local_folder FROM remote_mailboxes WHERE account_id=? AND local_folder LIKE 'imap:%'`, account)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	paths, used := map[string]string{}, map[string]bool{}
	for rows.Next() {
		var path, id string
		if err = rows.Scan(&path, &id); err != nil {
			return nil, nil, err
		}
		paths[path] = id
		used[id] = true
	}
	return paths, used, rows.Err()
}

func saveMailbox(ctx context.Context, tx *sql.Tx, account string, box mailproto.DiscoveredMailbox, folder string, started time.Time) error {
	key := account + ":" + box.RemoteName
	if _, err := tx.ExecContext(ctx, `INSERT INTO remote_mailboxes(id, account_id,remote_name,local_folder,updated_at)
 VALUES (?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET local_folder=excluded.local_folder
 WHERE remote_mailboxes.account_id=excluded.account_id AND remote_mailboxes.remote_name=excluded.remote_name`, key, account, box.RemoteName, folder, started.UnixMilli()); err != nil {
		return err
	}
	children := box.Delimiter != "" && !slices.Contains(box.Attrs, imap.MailboxAttrNoInferiors)
	if _, err := tx.ExecContext(ctx, `INSERT INTO imap_folders(mailbox_id,delimiter,selectable,can_create,present,listed_at)
 VALUES (?,?,?,?,1,?) ON CONFLICT(mailbox_id) DO UPDATE SET delimiter=excluded.delimiter,selectable=excluded.selectable,
 can_create=excluded.can_create,present=1,listed_at=excluded.listed_at WHERE listed_at<=excluded.listed_at`, key, box.Delimiter, !box.NoSelect, children, started.UnixNano()); err != nil {
		return err
	}
	return nil
}

// 只接管刚核对过邮件的同名文件夹。若目录已重命名、已有其他映射或列表过期，保留本机位置。
func LinkRecovered(tx *sql.Tx, account, folder string, box mailproto.DiscoveredMailbox, started time.Time) (bool, error) {
	if !IsCustom(folder) || box.LocalFolder != "custom" || box.NoSelect {
		return false, nil
	}
	var present bool
	err := tx.QueryRow(`SELECT b.local_folder=? AND f.present=1 AND f.selectable=1 FROM remote_mailboxes b
 JOIN imap_folders f ON f.mailbox_id=b.id WHERE b.account_id=? AND b.remote_name=?`, folder, account, box.RemoteName).Scan(&present)
	if err != sql.ErrNoRows {
		return present, err
	}
	var local string
	err = tx.QueryRow(`SELECT path FROM pst_folders WHERE account_id=? AND id=? AND cloud_id=''
 AND NOT EXISTS(SELECT 1 FROM remote_mailboxes b LEFT JOIN imap_folders f ON f.mailbox_id=b.id
 WHERE b.account_id=? AND (b.local_folder=? OR b.remote_name=? OR f.listed_at>?))`, account, folder, account, folder, box.RemoteName, started.UnixNano()).Scan(&local)
	if err == sql.ErrNoRows || err == nil && !strings.EqualFold(local, slashPath(box.RemoteName, box.Delimiter)) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err = saveMailbox(context.Background(), tx, account, box, folder, started); err != nil {
		return false, err
	}
	return true, mergeLocal(tx, account, folder, folder)
}
