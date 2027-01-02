package syncer

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"
	"sort"
	"strings"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

// 只选取从导入器写入且仍在本机的邮件。账号内的正常收信、发件和本地草稿均不属于上传范围。
const pendingImport = `m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id='' AND m.raw_blob_sha256<>''
 AND (m.folder IN ('inbox','sent','drafts','archive','spam','trash') OR m.folder LIKE 'imap:%')`

func PendingImportAccounts(ctx context.Context, db *sql.DB, job string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT id FROM accounts a WHERE protocol='imap' AND provider<>'local-archive' AND (
 EXISTS(SELECT 1 FROM pst_messages p JOIN messages m ON m.id=p.message_id WHERE m.account_id=a.id
 AND (?='' OR p.job_id=?) AND `+pendingImport+`)
 OR EXISTS(SELECT 1 FROM pst_folders f WHERE f.account_id=a.id AND f.cloud_id='' AND (?='' OR f.job_id=?))) ORDER BY id`, job, job, job, job)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (t *pstTransfer) folders(ctx context.Context) ([]*pstFolder, error) {
	tx, err := t.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var parent string
	if t.folder != "" {
		err = tx.QueryRowContext(ctx, `SELECT path FROM pst_folders WHERE id=? AND account_id=? AND cloud_id=''
 UNION ALL SELECT replace(m.remote_name,b.delimiter,'/') FROM remote_mailboxes m JOIN imap_folders b ON b.mailbox_id=m.id
 WHERE m.local_folder=? AND m.account_id=? AND b.present=1 AND b.selectable=1 LIMIT 1`, t.folder, t.account, t.folder, t.account).Scan(&parent)
		if err != nil {
			return nil, errImportChanged
		}
		parent += "/"
	}
	byID := map[string]*pstFolder{}
	rows, err := tx.QueryContext(ctx, `SELECT id,path,'' FROM pst_folders WHERE account_id=? AND cloud_id=''
 AND (?='' OR job_id=?) AND (? OR kind='pst') AND (?='' OR id=? OR instr(path,?)=1)
 UNION ALL SELECT m.local_folder,replace(m.remote_name,b.delimiter,'/'),m.remote_name FROM remote_mailboxes m JOIN imap_folders b ON b.mailbox_id=m.id
 WHERE ?<>'' AND m.account_id=? AND b.present=1 AND b.selectable=1 AND m.local_folder LIKE 'imap:%'
 AND (m.local_folder=? OR instr(replace(m.remote_name,b.delimiter,'/'),?)=1)`,
		t.account, t.job, t.job, t.allKinds, t.folder, t.folder, parent, t.folder, t.account, t.folder, parent)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var f pstFolder
		if err = rows.Scan(&f.id, &f.path, &f.bound); err != nil {
			rows.Close()
			return nil, err
		}
		byID[f.id] = &f
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	scope := []byte("[]")
	if t.folder != "" {
		scope, err = json.Marshal(slices.Collect(maps.Keys(byID)))
		if err != nil {
			return nil, err
		}
	}
	// 文件夹按邮件的当前位置确定，因此重命名及移动后无需重新导入文件。
	rows, err = tx.QueryContext(ctx, `SELECT m.folder,m.id,m.rfc_message_id,m.raw_blob_sha256,m.received_at,m.is_unread,
 m.is_starred,p.pending_box,p.text_only,p.incomplete FROM pst_messages p JOIN messages m ON m.id=p.message_id
 WHERE m.account_id=? AND (?='' OR p.job_id=?) AND (? OR p.kind='pst') AND `+pendingImport+`
 AND (?='' OR m.folder IN (SELECT value FROM json_each(?))) ORDER BY m.folder,m.id`, t.account, t.job, t.job, t.allKinds, t.folder, string(scope))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var m pstMessage
		if err = rows.Scan(&id, &m.id, &m.rfc, &m.sha, &m.received, &m.unread, &m.starred, &m.pending, &m.textOnly, &m.incomplete); err != nil {
			rows.Close()
			return nil, err
		}
		if byID[id] == nil {
			byID[id] = &pstFolder{id: id, path: importpath.Name(id)}
		}
		byID[id].messages = append(byID[id].messages, m)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	var folders []*pstFolder
	for _, f := range byID {
		if f.bound != "" && len(f.messages) == 0 {
			continue
		}
		if f.path == "" {
			err = tx.QueryRowContext(ctx, `SELECT path,'' FROM pst_folders WHERE id=? AND account_id=? AND cloud_id=''
 UNION ALL SELECT replace(m.remote_name,f.delimiter,'/'),m.remote_name FROM remote_mailboxes m JOIN imap_folders f ON f.mailbox_id=m.id
 WHERE m.local_folder=? AND m.account_id=? LIMIT 1`, f.id, t.account, f.id, t.account).Scan(&f.path, &f.bound)
			if err != nil {
				return nil, err
			}
		}
		folders = append(folders, f)
	}
	sort.Slice(folders, func(i, j int) bool {
		a, b := folders[i], folders[j]
		if a.path == b.path {
			return a.id < b.id
		}
		if first, second := strings.Count(a.path, "/"), strings.Count(b.path, "/"); first != second {
			return first < second
		}
		return a.path < b.path
	})
	return folders, tx.Commit()
}

func UploadPST(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, account, job string, report func(PSTProgress)) error {
	if job == "" {
		return errImportChanged
	}
	return withImportTransfer(ctx, sess, tm, account, func(t *pstTransfer) error {
		t.job, t.report = job, report
		return t.run(ctx)
	})
}
