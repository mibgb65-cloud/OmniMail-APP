package mailimport

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/outlook"
)

type pstSource struct {
	path, key          string
	folder, skip, read bool
	received           time.Time
}

func producePSTFile(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem) {
	seen := map[string]bool{}
	visit := func(item outlook.Item) error {
		source := item.Path
		if item.Index > 0 {
			source += fmt.Sprintf(" #%d", item.Index)
		}
		path := importpath.Outlook(item.Path)
		if path == "" && !item.Folder {
			// 存档根目录中的邮件使用收件箱，混合导入时不套用其他文件的目标。
			path = "INBOX"
		}
		if item.Folder {
			if importpath.OutlookContainer(path) || seen[path] {
				return ctx.Err()
			}
			// OST 还包含视图、索引等空目录。只在读到邮件时建立自定义路径和父目录。
			if f.Kind == SourceOST && importpath.Role(path) == "" {
				return ctx.Err()
			}
			seen[path] = true
		}
		meta := &pstSource{path: path, key: item.Key, folder: item.Folder, skip: item.Skip, read: item.Read, received: item.Received}
		sendWork(ctx, out, rawWorkItem{sourceLabel: source, pst: meta, readErr: item.Err, raw: item.Raw,
			modTime: f.ModTime, subdir: f.SubdirName, flags: localFlags{incomplete: item.Incomplete}})
		return ctx.Err()
	}
	file, err := f.Open()
	if err != nil {
		err = apperr.New(apperr.CodeInvalidInput, "Outlook 数据已变更或正在被独占使用")
	} else {
		defer file.Close()
		err = outlook.WalkFile(ctx, file, MaxSingleMessageBytes, visit)
	}
	if ctx.Err() == nil {
		sendWork(ctx, out, rawWorkItem{sourceLabel: filepath.Base(f.Path), fileDone: true, fileBytes: f.SizeBytes, readErr: err})
	}
}

func canUploadPST(db *sql.DB, account string) bool {
	var ok bool
	return db != nil && db.QueryRow(`SELECT protocol='imap' AND provider<>'local-archive' FROM accounts WHERE id=?`, account).Scan(&ok) == nil && ok
}
