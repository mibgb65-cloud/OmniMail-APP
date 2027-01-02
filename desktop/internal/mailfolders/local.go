package mailfolders

import (
	"context"
	"crypto/rand"
	"database/sql"
	"strings"

	"omnimail/internal/mailfolders/importpath"
)

// ImportTree 在当前写事务中按账户解析路径；多个客户端的同名目录共享一个标识。
type ImportTree struct {
	Account, Job string
	entries      map[string]Folder
}

func (t *ImportTree) load(tx *sql.Tx) error {
	if t.entries != nil {
		return nil
	}
	rows, err := tx.Query(`SELECT id,path,'/',1 FROM pst_folders WHERE account_id=? AND cloud_id=''
 UNION ALL SELECT m.local_folder,m.remote_name,f.delimiter,0 FROM remote_mailboxes m
 JOIN imap_folders f ON f.mailbox_id=m.id WHERE m.account_id=? AND f.present=1 AND f.selectable=1 AND m.local_folder LIKE 'imap:%'`, t.Account, t.Account)
	if err != nil {
		return err
	}
	defer rows.Close()
	t.entries = map[string]Folder{}
	for rows.Next() {
		var f Folder
		if err = rows.Scan(&f.ID, &f.Path, &f.Delimiter, &f.LocalOnly); err != nil {
			return err
		}
		path := slashPath(f.Path, f.Delimiter)
		if !f.LocalOnly && strings.Contains(path, "/") {
			t.entries[strings.ToLower(importpath.Clean(path))] = f
		}
		t.entries[strings.ToLower(path)] = f
	}
	return rows.Err()
}

func (t *ImportTree) Resolve(tx *sql.Tx, path, kind string) (string, error) {
	if role := importpath.Role(path); role != "" {
		return role, nil
	}
	if path == "" || len(path) > 4096 || strings.Count(path, "/") >= 80 {
		return "", invalid("邮件文件夹层级过多或路径太长")
	}
	if err := t.load(tx); err != nil {
		return "", err
	}
	var folder Folder
	var current string
	for _, part := range strings.Split(path, "/") {
		if current != "" {
			current += "/"
		}
		current += part
		if importpath.Role(current) != "" {
			continue
		}
		key := strings.ToLower(current)
		var exists bool
		folder, exists = t.entries[key]
		if !exists && strings.Contains(key, ".") {
			other, ok := t.entries[strings.ReplaceAll(key, ".", "．")]
			if ok && other.Delimiter == "." {
				folder, exists = other, true
			}
		}
		if exists {
			if folder.LocalOnly && kind == "pst" {
				if _, err := tx.Exec(`UPDATE pst_folders SET job_id=?,kind='pst' WHERE id=? AND job_id<>?`, t.Job, folder.ID, t.Job); err != nil {
					return "", err
				}
			}
			continue
		}
		var err error
		folder, err = insertLocal(tx, t.Account, current, t.Job, kind)
		if err != nil {
			return "", err
		}
		t.entries[key] = folder
	}
	return folder.ID, nil
}

func insertLocal(tx *sql.Tx, account, path, job, kind string) (Folder, error) {
	f := Folder{AccountID: account, ID: ID(account, "local/"+rand.Text()), Path: path, Delimiter: "/", LocalOnly: true, Selectable: true, CanCreate: true}
	_, err := tx.Exec(`INSERT INTO pst_folders(id,account_id,path,job_id,kind) VALUES(?,?,?,?,?)`, f.ID, account, path, job, kind)
	return f, err
}

func CheckImportTarget(db Queryer, account, id string) error {
	if IsStandardTarget(id) {
		return nil
	}
	if _, err := Local(db, account, id); err == nil {
		return nil
	}
	return CheckTarget(db, account, id)
}

func Local(db Queryer, account, id string) (Folder, error) {
	f := Folder{AccountID: account, ID: id, Delimiter: "/", LocalOnly: true, Selectable: true, CanCreate: true}
	if !IsCustom(id) {
		return Folder{}, invalid("请选择有效的本机文件夹")
	}
	err := db.QueryRow(`SELECT path FROM pst_folders WHERE account_id=? AND id=? AND cloud_id=''`, account, id).Scan(&f.Path)
	if err == sql.ErrNoRows {
		return Folder{}, invalid("本机文件夹已变动，请刷新后重试")
	}
	return f, err
}

// LIST 中出现了同一路径时，复用本机标识。邮件仍需经用户选择同步后才会写入服务器。
func adoptLocal(tx *sql.Tx, account, name, delimiter, remoteID string) (string, error) {
	path := slashPath(name, delimiter)
	var local string
	err := tx.QueryRow(`SELECT id FROM pst_folders WHERE account_id=? AND path=? COLLATE NOCASE AND cloud_id=''`, account, path).Scan(&local)
	if err == sql.ErrNoRows {
		return remoteID, nil
	}
	if err != nil {
		return "", err
	}
	if remoteID == "" {
		remoteID = local
	}
	return remoteID, mergeLocal(tx, account, local, remoteID)
}

func mergeLocal(tx *sql.Tx, account, local, remoteID string) error {
	var err error
	if local != remoteID {
		if _, err = tx.Exec(`UPDATE messages SET folder=? WHERE account_id=? AND folder=? AND remote_uid=0 AND remote_mailbox_id=''`, remoteID, account, local); err != nil {
			return err
		}
		if _, err = tx.Exec(`UPDATE pst_messages SET folder_id=? WHERE folder_id=? AND message_id IN (SELECT id FROM messages WHERE account_id=?)`, remoteID, local, account); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`DELETE FROM pst_folders WHERE account_id=? AND id=?`, account, local)
	return err
}

// 当 IMAP 分隔符或系统目录别名使同一目录在两端的名称不同时，沿用服务器的目录标识。
func LinkImport(ctx context.Context, db *sql.DB, account, local, path, target string) error {
	if !IsCustom(local) || !IsCustom(target) {
		return invalid("邮箱文件夹已变动，请重新确认")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = CheckTarget(tx, account, target); err != nil {
		return err
	}
	var current string
	err = tx.QueryRowContext(ctx, `SELECT path FROM pst_folders WHERE account_id=? AND id=? AND cloud_id=''`, account, local).Scan(&current)
	if err == sql.ErrNoRows {
		// LIST 已经按原路径合并过的目录无需再次处理。
		return nil
	}
	if err != nil {
		return err
	}
	if current != path {
		return invalid("本机文件夹已变动，请重新确认")
	}
	if err = mergeLocal(tx, account, local, target); err != nil {
		return err
	}
	return tx.Commit()
}
