package mailimport

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"time"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailimport/outlook"
)

type pstSource struct {
	path, key, job     string
	folder, skip, read bool
	received           time.Time
}

func producePSTFile(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem) {
	err := outlook.Walk(ctx, f.Path, MaxSingleMessageBytes, func(item outlook.Item) error {
		source := item.Path
		if item.Index > 0 {
			source += fmt.Sprintf(" #%d", item.Index)
		}
		meta := &pstSource{path: item.Path, key: item.Key, folder: item.Folder, skip: item.Skip, read: item.Read, received: item.Received}
		sendWork(ctx, out, rawWorkItem{sourceLabel: source, pst: meta, readErr: item.Err, raw: item.Raw, modTime: f.ModTime, subdir: f.SubdirName})
		return ctx.Err()
	})
	if ctx.Err() == nil {
		sendWork(ctx, out, rawWorkItem{sourceLabel: filepath.Base(f.Path), fileDone: true, fileBytes: f.SizeBytes, readErr: err})
	}
}

func (p *pstSource) id(account string) string { return mailfolders.ID(account, "\x00pst/"+p.path) }

func (p *pstSource) recordFolder(tx *sql.Tx, account string) error {
	// 多个解析 worker 可以先交付邮件，再交付目录标记。
	_, err := tx.Exec(`INSERT INTO pst_folders(id,account_id,path,job_id) VALUES(?,?,?,?)
 ON CONFLICT(id) DO UPDATE SET job_id=excluded.job_id WHERE job_id<>excluded.job_id`, p.id(account), account, p.path, p.job)
	return err
}

func (p *pstSource) retry(tx *sql.Tx, target string) error {
	// 同一 Message-ID 也可能来自别的来源。只补传本次选中且仍留在原目录的同一份 PST 内容。
	_, err := tx.Exec(`UPDATE pst_messages SET job_id=? WHERE message_id=(
 SELECT p.message_id FROM pst_messages p JOIN messages m ON m.id=p.message_id
 WHERE p.folder_id=? AND p.fingerprint=? AND m.folder=p.folder_id AND m.remote_uid=0
 ORDER BY p.message_id LIMIT 1)`, p.job, target, p.key)
	return err
}

func canUploadPST(db *sql.DB, account string) bool {
	var ok bool
	return db != nil && db.QueryRow(`SELECT protocol='imap' AND provider<>'local-archive' FROM accounts WHERE id=?`, account).Scan(&ok) == nil && ok
}
