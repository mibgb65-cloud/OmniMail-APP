package mailimport

import (
	"context"
	"database/sql"
	"strings"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/foxindex"
)

// 即使用户把多个地址手动导入同一个邮箱，原文件夹也只按同一个来源地址核对。
func sourceFolderHints(ctx context.Context, db *sql.DB, account string, parts []clientPart, order []int, rows []SourceProgress) map[string]*foxindex.FolderHints {
	hints := map[string]*foxindex.FolderHints{}
	for _, i := range order {
		if rows[i].AccountID != account {
			break
		}
		part := parts[i]
		if part.owner == "" || hints[part.owner] != nil || part.priority() != foxIndexPriority {
			continue
		}
		h := &foxindex.FolderHints{}
		hints[part.owner] = h
		if strings.EqualFold(part.owner, part.email) {
			readFolderHints(ctx, db, account, h)
		}
	}
	return hints
}

// 先根据此邮箱已经同步到本机的目录和编号恢复文件夹，离线时也可使用。
func readFolderHints(ctx context.Context, db *sql.DB, account string, hints *foxindex.FolderHints) {
	if db == nil {
		return
	}
	rows, err := db.QueryContext(ctx, `SELECT m.remote_uid,b.uid_validity,m.rfc_message_id,replace(b.remote_name,f.delimiter,'/')
 FROM remote_mailboxes b JOIN imap_folders f ON f.mailbox_id=b.id JOIN messages m ON m.remote_mailbox_id=b.id
 WHERE b.account_id=? AND m.account_id=b.account_id AND m.folder=b.local_folder AND b.local_folder LIKE 'imap:%'
 AND m.remote_uid>0 AND b.uid_validity>0 AND f.present=1 AND f.selectable=1 AND m.rfc_message_id<>''`, account)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var uid, validity uint32
		var mid, path string
		if rows.Scan(&uid, &validity, &mid, &path) == nil {
			hints.Remember(uid, validity, mid, importpath.Clean(path))
		}
	}
}
