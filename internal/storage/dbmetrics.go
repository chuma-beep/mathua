package storage

import (
	"context"
	"database/sql/driver"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	sqlite3 "github.com/mattn/go-sqlite3"
)

// DBQueryObserver receives one duration per database query or exec call. It is
// a package-level hook so the storage package does not import metering (which
// imports storage for its sink). The hook must never block or panic.
var (
	dbObserverMu sync.RWMutex
	dbObserver   func(time.Duration)
)

// SetDBQueryObserver installs the process-wide query observer. Passing nil
// removes it.
func SetDBQueryObserver(fn func(time.Duration)) {
	dbObserverMu.Lock()
	dbObserver = fn
	dbObserverMu.Unlock()
}

func observeDBQuery(d time.Duration) {
	dbObserverMu.RLock()
	fn := dbObserver
	dbObserverMu.RUnlock()
	if fn != nil {
		fn(d)
	}
}

// meteredConnector wraps a registered database/sql driver and counts every
// query and exec call with its elapsed time. It is used by both stores so
// SQLite and Postgres report the same metric.
type meteredConnector struct {
	name   string
	dsn    string
	driver driver.Driver
}

func newMeteredConnector(name, dsn string) driver.Connector {
	return &meteredConnector{name: name, dsn: dsn, driver: registeredDriver(name)}
}

func registeredDriver(name string) driver.Driver {
	switch name {
	case "sqlite3":
		return &sqlite3.SQLiteDriver{}
	case "pgx":
		return stdlib.GetDefaultDriver()
	default:
		return nil
	}
}

func (c *meteredConnector) Connect(ctx context.Context) (driver.Conn, error) {
	if c.driver == nil {
		return nil, errors.New("storage: metered connector has no driver")
	}
	conn, err := c.driver.Open(c.dsn)
	if err != nil {
		return nil, err
	}
	return &meteredConn{conn: conn}, nil
}

func (c *meteredConnector) Driver() driver.Driver { return c.driver }

type meteredConn struct {
	conn driver.Conn
}

func (c *meteredConn) Prepare(query string) (driver.Stmt, error) {
	st, err := c.conn.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &meteredStmt{stmt: st}, nil
}

func (c *meteredConn) Close() error { return c.conn.Close() }

func (c *meteredConn) CheckNamedValue(nv *driver.NamedValue) error {
	if chk, ok := c.conn.(driver.NamedValueChecker); ok {
		return chk.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

func (c *meteredConn) Begin() (driver.Tx, error) { return c.conn.Begin() }

func (c *meteredConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if b, ok := c.conn.(driver.ConnBeginTx); ok {
		return b.BeginTx(ctx, opts)
	}
	return c.conn.Begin()
}

func (c *meteredConn) Ping(ctx context.Context) error {
	if p, ok := c.conn.(driver.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}

func (c *meteredConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	start := time.Now()
	var (
		res driver.Result
		err error
	)
	if e, ok := c.conn.(driver.ExecerContext); ok {
		res, err = e.ExecContext(ctx, query, args)
	} else if e, ok := c.conn.(driver.Execer); ok {
		vals, convErr := namedToValues(args)
		if convErr != nil {
			return nil, convErr
		}
		res, err = e.Exec(query, vals)
	} else {
		st, prepErr := c.conn.Prepare(query)
		if prepErr != nil {
			observeDBQuery(time.Since(start))
			return nil, prepErr
		}
		defer st.Close()
		if se, ok := st.(driver.StmtExecContext); ok {
			res, err = se.ExecContext(ctx, args)
		} else {
			vals, convErr := namedToValues(args)
			if convErr != nil {
				return nil, convErr
			}
			res, err = st.Exec(vals)
		}
	}
	observeDBQuery(time.Since(start))
	return res, err
}

func (c *meteredConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	start := time.Now()
	var (
		rows driver.Rows
		err  error
	)
	if q, ok := c.conn.(driver.QueryerContext); ok {
		rows, err = q.QueryContext(ctx, query, args)
	} else if q, ok := c.conn.(driver.Queryer); ok {
		vals, convErr := namedToValues(args)
		if convErr != nil {
			return nil, convErr
		}
		rows, err = q.Query(query, vals)
	} else {
		st, prepErr := c.conn.Prepare(query)
		if prepErr != nil {
			observeDBQuery(time.Since(start))
			return nil, prepErr
		}
		defer st.Close()
		if sq, ok := st.(driver.StmtQueryContext); ok {
			rows, err = sq.QueryContext(ctx, args)
		} else {
			vals, convErr := namedToValues(args)
			if convErr != nil {
				return nil, convErr
			}
			rows, err = st.Query(vals)
		}
	}
	observeDBQuery(time.Since(start))
	return rows, err
}

type meteredStmt struct {
	stmt driver.Stmt
}

func (s *meteredStmt) Close() error  { return s.stmt.Close() }
func (s *meteredStmt) NumInput() int { return s.stmt.NumInput() }

func (s *meteredStmt) CheckNamedValue(nv *driver.NamedValue) error {
	if chk, ok := s.stmt.(driver.NamedValueChecker); ok {
		return chk.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

func (s *meteredStmt) Exec(args []driver.Value) (driver.Result, error) {
	start := time.Now()
	res, err := s.stmt.Exec(args)
	observeDBQuery(time.Since(start))
	return res, err
}

func (s *meteredStmt) Query(args []driver.Value) (driver.Rows, error) {
	start := time.Now()
	rows, err := s.stmt.Query(args)
	observeDBQuery(time.Since(start))
	return rows, err
}

func (s *meteredStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	start := time.Now()
	var (
		res driver.Result
		err error
	)
	if e, ok := s.stmt.(driver.StmtExecContext); ok {
		res, err = e.ExecContext(ctx, args)
	} else {
		vals, convErr := namedToValues(args)
		if convErr != nil {
			return nil, convErr
		}
		res, err = s.stmt.Exec(vals)
	}
	observeDBQuery(time.Since(start))
	return res, err
}

func (s *meteredStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	start := time.Now()
	var (
		rows driver.Rows
		err  error
	)
	if q, ok := s.stmt.(driver.StmtQueryContext); ok {
		rows, err = q.QueryContext(ctx, args)
	} else {
		vals, convErr := namedToValues(args)
		if convErr != nil {
			return nil, convErr
		}
		rows, err = s.stmt.Query(vals)
	}
	observeDBQuery(time.Since(start))
	return rows, err
}

func namedToValues(args []driver.NamedValue) ([]driver.Value, error) {
	out := make([]driver.Value, len(args))
	for i, a := range args {
		if a.Ordinal != 0 && a.Ordinal != i+1 {
			return nil, errors.New("storage: out-of-order named argument")
		}
		out[i] = a.Value
	}
	return out, nil
}

// Compile-time checks for the optional driver interfaces.
var (
	_ driver.Connector         = (*meteredConnector)(nil)
	_ driver.Conn              = (*meteredConn)(nil)
	_ driver.ConnBeginTx       = (*meteredConn)(nil)
	_ driver.ExecerContext     = (*meteredConn)(nil)
	_ driver.QueryerContext    = (*meteredConn)(nil)
	_ driver.Pinger            = (*meteredConn)(nil)
	_ driver.NamedValueChecker = (*meteredConn)(nil)
	_ driver.Stmt              = (*meteredStmt)(nil)
	_ driver.StmtExecContext   = (*meteredStmt)(nil)
	_ driver.StmtQueryContext  = (*meteredStmt)(nil)
	_ driver.NamedValueChecker = (*meteredStmt)(nil)
)
