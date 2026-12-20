package syncer

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"omnimail/internal/mailfolders"
)

type pstFolder struct {
	id, path, remote, cloud string
	count                   int
}

func (t *pstTransfer) folders(ctx context.Context) ([]pstFolder, error) {
	rows, err := t.db.QueryContext(ctx, `SELECT f.id,f.path,COUNT(m.id) FROM pst_folders f
 LEFT JOIN pst_messages p ON p.folder_id=f.id AND p.job_id=f.job_id
 LEFT JOIN messages m ON m.id=p.message_id AND m.account_id=f.account_id AND m.folder=f.id AND m.remote_uid=0
 WHERE f.job_id=? AND f.account_id=? GROUP BY f.id ORDER BY f.path`, t.job, t.account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var folders []pstFolder
	for rows.Next() {
		var f pstFolder
		if err = rows.Scan(&f.id, &f.path, &f.count); err != nil {
			return nil, err
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

func pstRemotePath(path, delim string) string {
	if !strings.HasPrefix(path, "Outlook - ") || strings.IndexFunc(path, unicode.IsControl) >= 0 || strings.ContainsAny(path, "*%\\") {
		return ""
	}
	if delim == "" && strings.Contains(path, "/") {
		return ""
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part == "" || part == "." || part == ".." {
			return ""
		}
		if delim != "" && delim != "/" {
			if delim == "." {
				parts[i] = strings.ReplaceAll(part, ".", "．")
			} else if strings.Contains(part, delim) {
				return ""
			}
		}
	}
	remote := strings.Join(parts, delim)
	if len(remote) > 1024 {
		return ""
	}
	return remote
}

func (t *pstTransfer) prepareFolders(ctx context.Context, folders []pstFolder) error {
	boxes, err := listIMAPFolders(ctx, t.cli)
	if err != nil {
		return errors.New("无法读取 IMAP 目录")
	}
	known := map[string]bool{}
	delimiter := ""
	for _, box := range boxes {
		if box.LocalFolder == "inbox" {
			delimiter = box.Delimiter
		}
		known[box.RemoteName] = true
	}
	for i := range folders {
		if err = ctx.Err(); err != nil {
			return err
		}
		f := &folders[i]
		f.remote = pstRemotePath(f.path, delimiter)
		if f.remote == "" || known[f.remote] {
			continue
		}
		t.progress.Path = f.path
		t.emit("")
		path := f.remote
		err = runIMAPActionWithTimeout(ctx, t.cli, imapControlCmdTimeout, "CREATE", func() error { return t.cli.Create(path, nil).Wait() })
		if err == nil {
			known[path] = true
			_ = runIMAPActionWithTimeout(ctx, t.cli, imapControlCmdTimeout, "SUBSCRIBE", func() error { return t.cli.Subscribe(path).Wait() })
		}
	}
	started := time.Now()
	boxes, err = listIMAPFolders(ctx, t.cli)
	if err != nil {
		return errors.New("无法确认 IMAP 目录创建结果")
	}
	if err = mailfolders.Reconcile(ctx, t.db, t.account, boxes, started); err != nil {
		return errPSTStore
	}
	ids := map[string]string{}
	for _, box := range boxes {
		if mailfolders.IsCustom(box.LocalFolder) && !box.NoSelect {
			ids[box.RemoteName] = box.LocalFolder
		}
	}
	for i := range folders {
		folders[i].cloud = ids[folders[i].remote]
	}
	return nil
}
