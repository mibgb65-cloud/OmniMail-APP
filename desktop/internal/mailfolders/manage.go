package mailfolders

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailproto"
)

func Lookup(db Queryer, account, id string) (Folder, error) {
	var f Folder
	if !IsCustom(id) || account == "" || len(account) > 512 {
		return f, invalid("请选择有效的邮箱和文件夹")
	}
	err := db.QueryRow(`SELECT m.local_folder,m.account_id,m.remote_name,f.delimiter,f.selectable,f.can_create,f.present
 FROM remote_mailboxes m JOIN imap_folders f ON f.mailbox_id=m.id
 WHERE m.account_id=? AND m.local_folder=? AND f.present=1 AND f.selectable=1`, account, id).Scan(&f.ID, &f.AccountID, &f.Path, &f.Delimiter, &f.Selectable, &f.CanCreate, &f.Present)
	if errors.Is(err, sql.ErrNoRows) {
		err = invalid("文件夹已变动，请刷新后重试")
	}
	return f, err
}

func protected(box mailproto.DiscoveredMailbox) bool {
	if box.LocalFolder != "custom" || box.NoSelect {
		return true
	}
	for _, a := range box.Attrs {
		switch a {
		case imap.MailboxAttrAll, imap.MailboxAttrArchive, imap.MailboxAttrDrafts, imap.MailboxAttrFlagged, imap.MailboxAttrJunk, imap.MailboxAttrSent, imap.MailboxAttrTrash, imap.MailboxAttrImportant, imap.MailboxAttrSnoozed, imap.MailboxAttrScheduled, imap.MailboxAttrMemos:
			return true
		}
	}
	return false
}

func PlanChange(db *sql.DB, f Folder, boxes []mailproto.DiscoveredMailbox, name string, remove bool) (string, error) {
	found := false
	for _, b := range boxes {
		child := f.Delimiter != "" && strings.HasPrefix(b.RemoteName, f.Path+f.Delimiter)
		if b.RemoteName != f.Path && !child {
			continue
		}
		if protected(b) {
			return "", invalid("系统文件夹和只读文件夹不支持此操作")
		}
		if child && remove {
			return "", invalid("请先处理子文件夹")
		}
		if !child {
			found = b.Delimiter == f.Delimiter
		}
	}
	if !found {
		return "", invalid("邮箱文件夹已变动，请同步邮箱后重试")
	}
	if remove {
		return "", checkEmpty(db, f)
	}
	if err := CheckInput(f.AccountID, f.ID, name); err != nil {
		return "", err
	}
	base := ""
	if f.Delimiter != "" {
		if i := strings.LastIndex(f.Path, f.Delimiter); i >= 0 {
			base = f.Path[:i] + f.Delimiter
		}
	}
	target, err := validatePath(boxes, base, f.Delimiter, name)
	if err != nil {
		return "", err
	}
	var exists bool
	err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM remote_mailboxes WHERE account_id=? AND (remote_name=? OR (?<>'' AND instr(remote_name,?)=1)))`, f.AccountID, target, f.Delimiter, target+f.Delimiter).Scan(&exists)
	if exists {
		return "", invalid("目标位置已存在同名文件夹或本地缓存")
	}
	if err == nil {
		err = checkLocalCollision(db, f.AccountID, target, f.Delimiter)
	}
	return target, err
}

func slashPath(path, delimiter string) string {
	if delimiter == "" {
		return path
	}
	return strings.ReplaceAll(path, delimiter, "/")
}

func checkLocalCollision(db Queryer, account, target, delimiter string) error {
	path := slashPath(target, delimiter)
	var exists bool
	err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pst_folders WHERE account_id=? AND cloud_id='' AND
 (path=? COLLATE NOCASE OR instr(lower(path),lower(?))=1))`, account, path, path+"/").Scan(&exists)
	if exists {
		return invalid("此位置已有本机文件夹，请先同步或更换名称")
	}
	return err
}

func checkEmpty(db Queryer, f Folder) error {
	var children bool
	prefix := slashPath(f.Path, f.Delimiter) + "/"
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pst_folders WHERE account_id=? AND cloud_id='' AND instr(path,?)=1)
 OR EXISTS(SELECT 1 FROM remote_mailboxes m JOIN imap_folders b ON b.mailbox_id=m.id
 WHERE m.account_id=? AND b.present=1 AND instr(replace(m.remote_name,b.delimiter,'/'),?)=1)`, f.AccountID, prefix, f.AccountID, prefix).Scan(&children); err != nil {
		return err
	}
	if children {
		return invalid("请先处理子文件夹")
	}

	var messages, queue, rules bool
	err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages WHERE account_id=? AND (folder=? OR remote_mailbox_id=?)),
 EXISTS(SELECT 1 FROM imap_op_queue WHERE account_id=? AND (target_folder=? OR remote_mailbox=?)),
 EXISTS(SELECT 1 FROM inbox_rules r, json_each(r.actions_json) a WHERE json_extract(a.value,'$.target')=?)`,
		f.AccountID, f.ID, f.AccountID+":"+f.Path, f.AccountID, f.ID, f.Path, f.ID).Scan(&messages, &queue, &rules)
	if err != nil {
		return err
	}
	switch {
	case messages:
		return invalid("请先移出文件夹中的邮件")
	case queue:
		return invalid("请等待文件夹中的操作同步完成")
	case rules:
		return invalid("请先更改指向此文件夹的收件规则")
	}
	return nil
}
