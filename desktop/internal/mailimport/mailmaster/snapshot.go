// Package mailmaster 从网易邮箱大师的本地邮件库和正文库中重建已缓存的邮件。
package mailmaster

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"

	"modernc.org/sqlite"
	"omnimail/internal/apperr"
	"omnimail/internal/mailimport/clients"
)

var errStore = apperr.New(apperr.CodeInvalidInput, "暂时无法读取网易邮箱大师的邮件")

type store struct {
	root                 string
	path                 string
	mail, body           *sql.DB
	hasCharset           bool
	metaQuery, partQuery string
}

func (s *store) close() {
	if s.mail != nil {
		s.mail.Close()
	}
	if s.body != nil {
		s.body.Close()
	}
	if s.path != "" {
		os.RemoveAll(s.path)
	}
}

// 在私有临时目录读取主库和已提交的 WAL，避免 SQLite 往客户端目录写入共享内存文件。
func (s *store) open(ctx context.Context, pair *clients.DatabasePair) error {
	if pair == nil {
		return errStore
	}
	s.root = filepath.Dir(pair.Metadata.Path)
	path, err := os.MkdirTemp("", "omnimail-import-*")
	if err != nil {
		return errStore
	}
	s.path = path
	files := append([]clients.File{pair.Metadata, pair.Content}, pair.Logs...)
	for _, file := range files {
		if err := s.copy(ctx, file); err != nil {
			return err
		}
	}
	for _, file := range files {
		fh, err := file.Open()
		if err != nil {
			return err
		}
		fh.Close()
	}
	for _, base := range files[:2] {
		wal, err := os.Lstat(base.Path + "-wal")
		if err == nil && wal.Size() > 0 && !hasLog(pair.Logs, base.Path+"-wal") {
			return errStore
		}
		if err != nil && !os.IsNotExist(err) {
			return errStore
		}
	}
	s.mail, err = s.openDB(ctx, "mail.db", "MailMeta")
	if err != nil {
		return errStore
	}
	s.body, err = s.openDB(ctx, "content.db", "MailContent")
	if err != nil {
		return errStore
	}
	var count int
	if s.body.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('MailContent') WHERE lower(name)='charset'").Scan(&count) != nil {
		return errStore
	}
	s.hasCharset = count > 0
	return s.prepareQueries(ctx)
}

func hasLog(files []clients.File, path string) bool {
	for _, file := range files {
		if file.Path == path {
			return true
		}
	}
	return false
}

func (s *store) copy(ctx context.Context, file clients.File) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	name := strings.ToLower(filepath.Base(file.Path))
	switch name {
	case "mail.db", "content.db", "mail.db-wal", "content.db-wal":
	default:
		return errStore
	}
	dst, err := os.OpenFile(filepath.Join(s.path, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errStore
	}
	defer dst.Close()
	buf := make([]byte, 256<<10)
	for remain := file.SizeBytes; remain > 0; {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, err := io.ReadFull(src, buf[:min(remain, int64(len(buf)))])
		if err != nil {
			return errStore
		}
		if _, err := dst.Write(buf[:n]); err != nil {
			return errStore
		}
		remain -= int64(n)
	}
	return nil
}

func (s *store) openDB(ctx context.Context, name, table string) (*sql.DB, error) {
	path := filepath.Join(s.path, name)
	db, err := sql.Open("sqlite", path+"?mode=ro&_pragma=query_only(1)&_pragma=trusted_schema(0)&_pragma=busy_timeout(1000)")
	if err != nil {
		return nil, errStore
	}
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(ctx)
	if err != nil {
		return db, errStore
	}
	defer conn.Close()
	const sqliteLimitLength = 0
	if _, err = sqlite.Limit(conn, sqliteLimitLength, 105<<20); err != nil {
		return db, errStore
	}
	var n int
	err = conn.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_list WHERE schema='main' AND name=? COLLATE NOCASE AND type='table'", table).Scan(&n)
	if err != nil || n != 1 {
		return db, errStore
	}
	return db, nil
}
