package mailfolders

import (
	"database/sql"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

type Queryer interface {
	QueryRow(string, ...any) *sql.Row
}

func CheckTarget(db Queryer, account, folder string) error {
	if !IsCustom(folder) || account == "" || account == "all" {
		return invalid("请选择同一邮箱的文件夹")
	}
	var ok int
	err := db.QueryRow(`SELECT 1 FROM remote_mailboxes m JOIN imap_folders f ON f.mailbox_id=m.id
 WHERE m.account_id=? AND m.local_folder=? AND f.present=1 AND f.selectable=1`, account, folder).Scan(&ok)
	if err == sql.ErrNoRows {
		return invalid("目标文件夹不可用，请重新选择")
	}
	return err
}

func IsStandardTarget(folder string) bool {
	switch folder {
	case "inbox", "archive", "spam", "trash", "sent", "drafts":
		return true
	}
	return false
}

func invalid(message string) error { return apperr.New(apperr.CodeInvalidInput, message) }

func CheckInput(account, parent, name string) error {
	if account == "" || len(account) > 512 || (parent != "" && !IsCustom(parent)) {
		return invalid("邮箱或父文件夹无效")
	}
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 100 || strings.ContainsAny(name, "*%/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 || name == "." || name == ".." || (parent == "" && strings.EqualFold(name, "INBOX")) {
		return invalid("请填写有效的文件夹名称，最多 100 个字符，不能包含 *、%、/、\\")
	}
	return nil
}

func CreatePath(db Queryer, boxes []mailproto.DiscoveredMailbox, account, parent, name string) (string, error) {
	if err := CheckInput(account, parent, name); err != nil {
		return "", err
	}
	var base, delimiter, parentPath string
	if parent != "" {
		if err := db.QueryRow(`SELECT remote_name FROM remote_mailboxes WHERE account_id=? AND local_folder=?`, account, parent).Scan(&parentPath); err != nil {
			return "", invalid("父文件夹已失效，请刷新文件夹")
		}
	}
	for _, b := range boxes {
		if parent == "" && b.LocalFolder == "inbox" {
			delimiter = b.Delimiter
		}
		if parent != "" && b.LocalFolder == "custom" && b.RemoteName == parentPath {
			if b.Delimiter == "" || slices.Contains(b.Attrs, imap.MailboxAttrNoInferiors) {
				return "", invalid("此文件夹不支持子文件夹")
			}
			base, delimiter = b.RemoteName+b.Delimiter, b.Delimiter
			break
		}
	}
	if parent != "" && base == "" {
		return "", invalid("父文件夹已失效，请刷新文件夹")
	}
	target, err := validatePath(boxes, base, delimiter, name)
	if err == nil {
		err = checkLocalCollision(db, account, target, delimiter)
	}
	return target, err
}

// ImportCreatePath 的父级来自刚读取的邮箱列表，可能还没保存到本机。
func ImportCreatePath(boxes []mailproto.DiscoveredMailbox, account, parentID, base, delimiter, name string) (string, error) {
	if err := CheckInput(account, parentID, name); err != nil {
		return "", err
	}
	return validatePath(boxes, base, delimiter, name)
}

func validatePath(boxes []mailproto.DiscoveredMailbox, base, delimiter, name string) (string, error) {
	if delimiter != "" && strings.Contains(name, delimiter) {
		return "", invalid("名称中不能包含邮箱的名称分隔符")
	}
	path := base + name
	if len(path) > 1024 {
		return "", invalid("文件夹路径过长")
	}
	for _, b := range boxes {
		if strings.EqualFold(b.RemoteName, path) {
			return "", invalid("此位置已存在同名文件夹")
		}
	}
	if mailproto.FolderForJMAPRole("", path) != "custom" || mailproto.IMAPRootAlias(path) != "" {
		return "", invalid("名称与系统文件夹冲突，请更换名称")
	}
	return path, nil
}
