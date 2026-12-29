package bugtracksql

import (
	"context"
	"database/sql/driver"
)

// bugtrackStmt wraps a driver.Stmt.
type bugtrackStmt struct {
	stmt  driver.Stmt
	conn  *bugtrackConn
	query string
}

func newStmt(s driver.Stmt, conn *bugtrackConn, query string) driver.Stmt {
	return &bugtrackStmt{stmt: s, conn: conn, query: query}
}

// Close implements driver.Stmt.
func (s *bugtrackStmt) Close() error { return s.stmt.Close() }

// NumInput implements driver.Stmt.
func (s *bugtrackStmt) NumInput() int { return s.stmt.NumInput() }

// Exec implements driver.Stmt.
func (s *bugtrackStmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.stmt.Exec(args) //nolint:staticcheck // required by driver.Stmt; ExecContext covers the modern path.
}

// Query implements driver.Stmt.
func (s *bugtrackStmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.stmt.Query(args) //nolint:staticcheck // required by driver.Stmt; QueryContext covers the modern path.
}

// ExecContext implements driver.StmtExecContext with fallback to Exec.
func (s *bugtrackStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (res driver.Result, err error) {
	if ec, ok := s.stmt.(driver.StmtExecContext); ok {
		span := startQuerySpan(ctx, s.conn, s.conn.cfg, opExec, s.query)
		defer func() { finishSpan(span, err) }()
		return ec.ExecContext(ctx, args)
	}
	values, cerr := namedValuesToValues(args)
	if cerr != nil {
		return nil, cerr
	}
	select {
	default:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	span := startQuerySpan(ctx, s.conn, s.conn.cfg, opExec, s.query)
	defer func() { finishSpan(span, err) }()
	return s.stmt.Exec(values) //nolint:staticcheck // legacy driver.Stmt.Exec fallback is intentional.
}

// QueryContext implements driver.StmtQueryContext with fallback to Query.
func (s *bugtrackStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (rows driver.Rows, err error) {
	if qc, ok := s.stmt.(driver.StmtQueryContext); ok {
		span := startQuerySpan(ctx, s.conn, s.conn.cfg, opQuery, s.query)
		defer func() { finishSpan(span, err) }()
		return qc.QueryContext(ctx, args)
	}
	values, cerr := namedValuesToValues(args)
	if cerr != nil {
		return nil, cerr
	}
	select {
	default:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	span := startQuerySpan(ctx, s.conn, s.conn.cfg, opQuery, s.query)
	defer func() { finishSpan(span, err) }()
	return s.stmt.Query(values) //nolint:staticcheck // legacy driver.Stmt.Query fallback is intentional.
}

// CheckNamedValue implements driver.NamedValueChecker when the underlying
// statement supports it.
func (s *bugtrackStmt) CheckNamedValue(nv *driver.NamedValue) error {
	if ch, ok := s.stmt.(driver.NamedValueChecker); ok {
		return ch.CheckNamedValue(nv)
	}
	if s.conn != nil {
		return s.conn.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

// ColumnConverter implements driver.ColumnConverter when the underlying
// statement supports it.
func (s *bugtrackStmt) ColumnConverter(idx int) driver.ValueConverter {
	if cc, ok := s.stmt.(driver.ColumnConverter); ok { //nolint:staticcheck // ColumnConverter is deprecated but still honored by the stdlib.
		return cc.ColumnConverter(idx)
	}
	return driver.DefaultParameterConverter
}
