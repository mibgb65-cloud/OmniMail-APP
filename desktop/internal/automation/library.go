package automation

import (
	"context"
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/documentread"
)

// 在事务外枚举资料库，只记相对路径、大小和修改时间。首次扫描和切换目录只建基线。
func ScanLibrary(ctx context.Context, db *sql.DB, dir string, at time.Time) error {
	if dir == "" {
		return nil
	}
	var needed bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM automation_specs s JOIN agent_automations a ON s.task_id=a.id WHERE a.enabled=1 AND s.event='library_changed' AND s.scan_at<=?)`, at.UnixMilli()-30000).Scan(&needed)
	if err != nil || !needed {
		return err
	}
	root, err := config.ValidateAgentKnowledgeDir(dir)
	if err != nil || root == "" {
		return err
	}
	files := map[string]string{}
	visited := 0
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if path != root && oneOf(d.Name(), ".git", "node_modules", ".omnimail") {
				return filepath.SkipDir
			}
			return nil
		}
		if !documentread.Supported(d.Name()) {
			return nil
		}
		visited++
		if visited > 10000 {
			return invalid("资料库文件过多，无法检查全部变化")
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !filepath.IsLocal(name) || strings.Contains(name, ":") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() && info.Size() <= 32<<20 {
			files[filepath.ToSlash(name)] = fileStamp(info)
		}
		return nil
	})
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT s.task_id FROM automation_specs s JOIN agent_automations a ON s.task_id=a.id WHERE a.enabled=1 AND s.event='library_changed' AND s.scan_at<=?`, at.UnixMilli()-30000)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return err
		}
		task, err := loadTask(tx, id)
		if err != nil {
			return err
		}
		if err = compareLibrary(tx, task, fingerprint(root), maps.Clone(files), at.UnixMilli()); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

func compareLibrary(tx *sql.Tx, t Task, root string, files map[string]string, now int64) error {
	previous := map[string]string{}
	rows, err := tx.Query(`SELECT object_id,stamp FROM automation_matches WHERE task_id=?`, t.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name, stamp string
		if err = rows.Scan(&name, &stamp); err != nil {
			return err
		}
		previous[name] = stamp
	}
	if err = rows.Err(); err != nil {
		return err
	}
	baseline := previous[""] != root
	files[""] = root
	for name := range previous {
		if files[name] == "" {
			files[name] = ""
		}
	}
	for name, stamp := range files {
		old := previous[name]
		if stamp == old {
			continue
		}
		kind := "changed"
		if stamp == "" {
			kind = "deleted"
			_, err = tx.Exec(`DELETE FROM automation_matches WHERE task_id=? AND object_id=?`, t.ID, name)
		} else {
			if old == "" {
				kind = "created"
			}
			_, err = tx.Exec(`INSERT OR REPLACE INTO automation_matches(task_id,object_id,stamp) VALUES (?,?,?)`, t.ID, name, stamp)
		}
		if err != nil {
			return err
		}
		if baseline || name == "" {
			continue
		}
		event := Event{Name: "library_changed", Root: root, Stamp: stamp, Object: name, At: now, Value: strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), "."), Previous: kind}
		if err = handle(tx, t, event); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`UPDATE automation_specs SET scan_at=? WHERE task_id=?`, now, t.ID)
	return err
}

func fileStamp(info os.FileInfo) string {
	return number(info.Size()) + "/" + number(info.ModTime().UnixNano())
}

// 队列中只保留目录指纹。换库、同名文件被替换或删除后又出现，都过期跳过。
func (e Event) currentFile(dir string) bool {
	root, err := config.ValidateAgentKnowledgeDir(dir)
	if err != nil || root == "" || e.Root != fingerprint(root) || !filepath.IsLocal(e.Object) || strings.Contains(e.Object, ":") {
		return false
	}
	base, err := os.OpenRoot(root)
	if err != nil {
		return false
	}
	defer base.Close()
	info, err := base.Lstat(filepath.FromSlash(e.Object))
	if e.Previous == "deleted" {
		return os.IsNotExist(err)
	}
	return err == nil && info.Mode().IsRegular() && e.Stamp == fileStamp(info)
}
