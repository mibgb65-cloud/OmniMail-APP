package chatview

import (
	"context"
	"database/sql/driver"
	"sync/atomic"
)

type countedConnector struct {
	driver.Connector
	count atomic.Int64
}

func (c *countedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &countedConn{Conn: raw, count: &c.count}, nil
}

type countedConn struct {
	driver.Conn
	count *atomic.Int64
}

func (c *countedConn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

func (c *countedConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	s, err := c.Conn.(driver.ConnPrepareContext).PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	return &countedStmt{Stmt: s, count: c.count}, nil
}

func (c *countedConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	c.record(err)
	return rows, err
}

func (c *countedConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	result, err := c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
	c.record(err)
	return result, err
}

func (c *countedConn) record(err error) {
	// ErrSkip 会回退到 prepared statement；只在真正执行的一层计数。
	if err != driver.ErrSkip {
		c.count.Add(1)
	}
}

func (c *countedConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	return c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
}

func (c *countedConn) Ping(ctx context.Context) error {
	return c.Conn.(driver.Pinger).Ping(ctx)
}

func (c *countedConn) ResetSession(ctx context.Context) error {
	return c.Conn.(driver.SessionResetter).ResetSession(ctx)
}

func (c *countedConn) IsValid() bool {
	return c.Conn.(driver.Validator).IsValid()
}

type countedStmt struct {
	driver.Stmt
	count *atomic.Int64
}

func (s *countedStmt) Query(args []driver.Value) (driver.Rows, error) {
	s.count.Add(1)
	return s.Stmt.Query(args)
}

func (s *countedStmt) Exec(args []driver.Value) (driver.Result, error) {
	s.count.Add(1)
	return s.Stmt.Exec(args)
}

func (s *countedStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	s.count.Add(1)
	return s.Stmt.(driver.StmtQueryContext).QueryContext(ctx, args)
}

func (s *countedStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	s.count.Add(1)
	return s.Stmt.(driver.StmtExecContext).ExecContext(ctx, args)
}
