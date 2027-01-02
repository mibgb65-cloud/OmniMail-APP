package mailfolders

import (
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders/importpath"
)

func CreateLocal(db *sql.DB, account, parent, name string) (Folder, error) {
	name = strings.TrimSpace(name)
	if err := CheckInput(account, parent, name); err != nil {
		return Folder{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return Folder{}, err
	}
	defer tx.Rollback()
	var exists bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM accounts WHERE id=?)", account).Scan(&exists); err != nil {
		return Folder{}, err
	}
	if !exists {
		return Folder{}, invalid("请选择有效的邮箱")
	}
	path := name
	if parent != "" {
		f, err := Local(tx, account, parent)
		if err != nil {
			return Folder{}, err
		}
		path = f.Path + "/" + name
	}
	if err = availablePath(tx, account, path, ""); err != nil {
		return Folder{}, err
	}
	folder, err := insertLocal(tx, account, path, "", "local")
	if err != nil {
		return Folder{}, err
	}
	return folder, tx.Commit()
}

func availablePath(tx *sql.Tx, account, path, exclude string) error {
	if importpath.Role(path) != "" {
		return invalid("名称与系统文件夹重复，请更换名称")
	}
	if len(path) > 1024 || strings.Count(path, "/") >= 80 {
		return invalid("文件夹路径太长")
	}
	var exists bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pst_folders WHERE account_id=? AND id<>? AND path=? COLLATE NOCASE)
 OR EXISTS(SELECT 1 FROM remote_mailboxes m JOIN imap_folders f ON m.id=f.mailbox_id
 WHERE m.account_id=? AND replace(m.remote_name,f.delimiter,'/')=? COLLATE NOCASE)`, account, exclude, path, account, path).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return invalid("此位置已存在同名文件夹")
	}
	return nil
}

// 本机操作与线上操作分别校验。打开弹窗后如果目录已经同步，不能将原先的本机删除升级为服务器删除。
func ManageLocal(db *sql.DB, account, id, name string, remove bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	f, err := Local(tx, account, id)
	if err != nil {
		return err
	}
	var pending bool
	if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pst_messages p JOIN messages m ON p.message_id=m.id
 JOIN pst_folders f ON m.folder=f.id WHERE m.account_id=? AND p.pending_box<>'' AND (f.id=? OR instr(f.path,?)=1))`, account, id, f.Path+"/").Scan(&pending); err != nil {
		return err
	}
	if pending {
		return invalid("请等邮件同步完成后再更改文件夹")
	}
	if remove {
		if err = checkEmpty(tx, f); err != nil {
			return err
		}
		_, err = tx.Exec(`DELETE FROM pst_folders WHERE id=? AND account_id=? AND cloud_id=''`, id, account)
	} else {
		name = strings.TrimSpace(name)
		if err = CheckInput(account, id, name); err != nil {
			return err
		}
		target := f.Path[:strings.LastIndex(f.Path, "/")+1] + name
		if err = availablePath(tx, account, target, id); err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE pst_folders SET path=? || substr(path,length(?)+1)
 WHERE account_id=? AND cloud_id='' AND (id=? OR instr(path,?)=1)`, target, f.Path, account, id, f.Path+"/")
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// FinishImportFolder 仅合并已清空且自预览后没有更名的本机目录。
func FinishImportFolder(tx *sql.Tx, account, id, path, job string, selected bool) error {
	f := Folder{AccountID: account, ID: id, Path: path, Delimiter: "/"}
	if err := checkEmpty(tx, f); err != nil {
		if apperr.CodeOf(err) == apperr.CodeInvalidInput {
			return nil
		}
		return err
	}
	_, err := tx.Exec(`DELETE FROM pst_folders WHERE account_id=? AND id=? AND path=? AND cloud_id=''
 AND (? OR kind<>'local') AND (?='' OR job_id=?)`, account, id, path, selected, job, job)
	return err
}
