package mailimport

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type txStarter interface {
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
}

// 导入写入使用独立连接并暂缓自动 WAL checkpoint，结束时统一落盘，避免每批提交都刷盘。
func newImportWriter(ctx context.Context, db *sql.DB) (txStarter, func()) {
	if db == nil || db.Stats().MaxOpenConnections == 1 {
		return db, func() {}
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return db, func() {}
	}
	var previous int
	if err := conn.QueryRowContext(ctx, "PRAGMA wal_autocheckpoint").Scan(&previous); err != nil {
		conn.Close()
		return db, func() {}
	}
	if _, err := conn.ExecContext(ctx, "PRAGMA wal_autocheckpoint=0"); err != nil {
		conn.Close()
		return db, func() {}
	}
	return conn, func() {
		cctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = conn.ExecContext(cctx, "PRAGMA wal_checkpoint(PASSIVE)")
		_, _ = conn.ExecContext(cctx, fmt.Sprintf("PRAGMA wal_autocheckpoint=%d", previous))
		_ = conn.Close()
	}
}
