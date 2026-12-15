package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lib/pq"
	"github.com/tramhq/tram/internal/dbopen"
)

// OpenReader opens an existing SQLite filename or PostgreSQL URL without
// migrating. SQLite opens the file read-only and may create WAL side files.
// PostgreSQL defaults each connection to read-only and starts database/sql
// transactions read-only even with zero TxOptions. SQL can override this.
// Use a role with only the required SELECT grants.
//
// In a PostgreSQL sql.Conn.Raw callback, call Unwrap() driver.Conn on the
// reader connection before passing it to pq functions such as pq.NoticeHandler.
func OpenReader(ctx context.Context, name string) (*Database, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" || strings.ContainsRune(name, 0) {
		return nil, errors.New("provide an existing SQLite filename or PostgreSQL URL")
	}
	driver, err := databaseDriver(name)
	if err != nil {
		return nil, err
	}
	postgres := driver == "postgres"
	var pool *sql.DB
	if postgres {
		pool, err = postgresReader(name)
	} else {
		pool, err = sqliteReader(name)
	}
	if err != nil {
		return nil, err
	}
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		// Driver errors can contain connection details.
		if postgres {
			return nil, errors.New("cannot connect to PostgreSQL reader. Check the database name, reader credentials and connection options")
		}
		return nil, errSQLiteReader
	}
	return &Database{DB: pool, postgres: postgres}, nil
}

var errSQLiteReader = errors.New("cannot open SQLite reader. Check the file exists and is readable")

func sqliteReader(name string) (*sql.DB, error) {
	if name == ":memory:" || strings.HasPrefix(name, "file:") {
		return nil, errors.New("provide a SQLite filename, not a connection URI")
	}
	// Let the OS check traversal permissions before resolving .. away.
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errSQLiteReader
	}
	path, err := readerPath(name)
	if err != nil {
		return nil, errSQLiteReader
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") { // Windows drive letter
		path = "/" + path
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"}
	return sql.Open("sqlite", uri.String())
}

func readerPath(name string) (string, error) {
	// Windows resolves .. before following links. On Unix, Abs would
	// erase the directory before .. even if it is a symlink or missing.
	if runtime.GOOS == "windows" {
		return filepath.Abs(name)
	}
	if !filepath.IsAbs(name) {
		dir, err := os.Getwd()
		if err != nil {
			return "", err
		}
		name = dir + "/" + name
	}
	return filepath.EvalSymlinks(name)
}

func postgresReader(name string) (*sql.DB, error) {
	invalid := errors.New("provide a valid PostgreSQL URL naming the database to read")
	u, err := url.Parse(name)
	if err != nil || strings.Contains(name, "%00") || strings.Contains(name, "#") {
		return nil, invalid
	}
	// pq uses URL.Query, which silently discards malformed parameters.
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || (strings.Trim(u.Path, "/") == "" && q.Get("dbname") == "") {
		return nil, invalid
	}
	cfg, err := pq.NewConfig(name)
	if err != nil {
		return nil, invalid
	}
	// PostgreSQL treats parameter names case-insensitively. Sending two
	// spellings would leave the effective default up to map iteration order.
	const key = "default_transaction_read_only"
	for k := range cfg.Runtime {
		if strings.EqualFold(k, key) {
			delete(cfg.Runtime, k)
		}
	}
	cfg.Runtime[key] = "on"
	connector, err := pq.NewConnectorConfig(cfg)
	if err != nil {
		return nil, invalid
	}
	return sql.OpenDB(readerConnector{connector}), nil
}

// Keep the configured connector so replacements use the same startup options.
type readerConnector struct{ driver.Connector }

type postgresConn interface {
	dbopen.Connection
	driver.NamedValueChecker
}

func (c readerConnector) Connect(ctx context.Context) (driver.Conn, error) {
	raw, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	conn, ok := raw.(postgresConn)
	if !ok {
		raw.Close()
		return nil, errors.New("incompatible PostgreSQL reader connection")
	}
	return readerConn{conn}, nil
}

type readerConn struct{ postgresConn }

func (c readerConn) Unwrap() driver.Conn { return c.postgresConn }

func (c readerConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	// pq sends READ WRITE for false, overriding the connection default even
	// when the caller used DB.Begin or Conn.BeginTx with nil options.
	opts.ReadOnly = true
	return c.postgresConn.BeginTx(ctx, opts)
}
