// Package db runs Tram migrations and opens the application's SQL database.
package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/url"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tramhq/tram/internal/dbopen"

	"github.com/lib/pq"
	"modernc.org/sqlite"
)

type Database struct {
	*sql.DB
	postgres bool
}

// Invalid reports a validation message safe to show to the caller.
// Keep database and other internal errors separate.
type Invalid string

func (message Invalid) Error() string { return string(message) }

// ValidateText checks that both SQLite and PostgreSQL can store the text.
func ValidateText(values ...string) error {
	for _, value := range values {
		if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			return Invalid("Text must be valid UTF-8 without null characters.")
		}
	}
	return nil
}

// Executor is the query surface shared by *sql.DB and *sql.Tx.
type Executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Context binds typed queries to the current request, transaction or test database.
type Context interface {
	context.Context
	DB() Executor
}

// Scanner is the common Scan method of sql.Row and sql.Rows.
type Scanner interface {
	Scan(...any) error
}

// Collect scans the remaining rows and closes them. An empty result gives
// a nil slice. Check the error before using the records. An iteration error
// can leave you with only part of the result.
//
// For the Account and Invoice scaffolds, add app/models/invoice_page.go.
// Follow All in app/models/invoice_gen.go for the account key, column list
// and matching scanner. Leave the generated file alone.
//
//	package models
//
//	import (
//		"strconv"
//
//		"github.com/tramhq/tram/db"
//	)
//
//	func (q InvoiceQuery) Page(ctx db.Context, before int64) ([]Invoice, int64, error) {
//		const size = 20
//		query := "SELECT " + invoiceProjection + " FROM invoices WHERE account_id = $1"
//		args := []any{q.accountID}
//		if before != 0 {
//			query += " AND id < $2"
//			args = append(args, before)
//		}
//		query += " ORDER BY id DESC LIMIT " + strconv.Itoa(size+1)
//		rows, err := ctx.DB().QueryContext(ctx, query, args...)
//		if err != nil {
//			return nil, 0, err
//		}
//		items, err := db.Collect(rows, readInvoiceProjection)
//		if err != nil {
//			return nil, 0, err
//		}
//		if len(items) > size {
//			return items[:size], items[size-1].ID, nil
//		}
//		return items, 0, nil
//	}
//
// After checking access to the account, read the first page.
//
//	items, older, err := account.Invoices().Page(ctx, 0)
//
// Check err. Show an older link only when older is nonzero. Pass that last
// displayed ID as the before argument on the same account.
//
// This example assumes positive IDs. The highest IDs come first. Commit
// order can differ. Changing an invoice’s account or status can move it
// into or out of a filtered list between reads.
//
// Apply any status filter in SQL before the limit. Check the query plan on
// your data. In a test, create 21 invoices. Expect 20 on the first page and
// just the oldest on the second even if you insert another between reads.
func Collect[T any](rows *sql.Rows, scan func(Scanner) (T, error)) ([]T, error) {
	defer rows.Close()
	var records []T
	for rows.Next() {
		record, err := scan(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

const defaultDatabase = "tram.sqlite3"

func databaseDriver(name string) (string, error) {
	scheme, _, ok := strings.Cut(name, "://")
	if !ok {
		return "sqlite", nil
	}
	// Never include connection details or an unrecognized scheme in errors.
	const supported = " Expected a SQLite filename or PostgreSQL URL"
	switch scheme {
	case "postgres", "postgresql":
		return "postgres", checkPostgresURL(name)
	case "mysql", "mysql2":
		return "", errors.New("MySQL is not yet supported." + supported)
	default:
		return "", errors.New("unsupported database URL." + supported)
	}
}

// pq takes the first value for each URL key. Case variants can reach
// PostgreSQL as separate startup settings in a different order on reconnect.
func checkPostgresURL(name string) error {
	if strings.ContainsRune(name, 0) || strings.Contains(name, "%00") || strings.Contains(name, "#") {
		return errors.New("invalid PostgreSQL URL. Remove NUL bytes and encode literal # characters as %23.")
	}
	invalid := errors.New("invalid PostgreSQL URL. Check the encoding and use option names without spaces or equals signs.")
	u, err := url.Parse(name)
	if err != nil {
		return invalid
	}
	// URL.Query silently drops malformed options.
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return invalid
	}
	seen := make(map[string]string, len(query))
	for key, values := range query {
		// pq converts each decoded key to a connection string keyword.
		if key == "" || strings.ContainsRune(key, '=') || strings.IndexFunc(key, unicode.IsSpace) >= 0 {
			return invalid
		}
		key = strings.ToLower(key)
		for _, v := range values {
			if first, ok := seen[key]; ok && first != v {
				return errors.New("conflicting PostgreSQL URL options. Use one value per option, regardless of capitalization.")
			}
			seen[key] = v
		}
	}
	return nil
}

var errSQLiteFile = errors.New("cannot open SQLite file. Check the filename and parent directory")

// SQLite can collapse a component followed by .. even when the OS cannot
// traverse it. Check the original path first. Only the final file may be
// missing, and a dangling symlink is not a new file.
func sqliteFile(name string) (os.FileInfo, error) {
	info, err := os.Stat(name)
	if err == nil && info.Mode().IsRegular() {
		return info, nil
	}
	if !os.IsNotExist(err) {
		return nil, errSQLiteFile
	}
	if _, err := os.Lstat(name); !os.IsNotExist(err) {
		return nil, errSQLiteFile
	}
	dir, _ := splitPath(name)
	if parent, err := os.Stat(dir); err != nil || !parent.IsDir() {
		return nil, errSQLiteFile
	}
	return nil, nil
}

// Open accepts a SQLite filename or a PostgreSQL URL. A blank name uses
// a local file so a deployed binary also works in an empty directory.
// SQLite transactions reserve the writer when they start. Passing
// &sql.TxOptions{ReadOnly: true} to BeginTx skips that reservation but
// does not prevent writes on SQLite.
//
// PostgreSQL reads connection options such as PGOPTIONS when the pool
// opens. Open a new pool to pick up changes to those options.
// PostgreSQL URLs must have no fragment or NUL byte. Query option names
// cannot be empty or contain whitespace or equals signs. Repeated names
// (ignoring case) must have identical values after URL decoding.
func Open(ctx context.Context, name string) (*Database, error) {
	if name == "" {
		name = defaultDatabase
	}
	kind, err := databaseDriver(name)
	if err != nil {
		return nil, err
	}
	var connector driver.Connector
	switch kind {
	case "sqlite":
		if strings.Contains(name, "?") {
			return nil, errors.New("expected a SQLite filename or PostgreSQL URL")
		}
		if name != ":memory:" && !strings.HasPrefix(name, "file:") {
			if _, err := sqliteFile(name); err != nil {
				return nil, err
			}
		}
		// Reserve SQLite's writer before a transaction reads, since upgrading
		// a read lock can fail immediately despite the busy timeout.
		name += "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
		connector, err = sqlite.NewConnector(name)
	case "postgres":
		connector, err = pq.NewConnector(name)
	default:
		return nil, errors.New("unsupported database driver")
	}
	if err != nil {
		return nil, err
	}
	if test, ok := ctx.(dbopen.Context); ok {
		connector = test.Wrap(connector)
	}
	pool := sql.OpenDB(connector)
	if kind == "sqlite" {
		// In particular, every connection to :memory: has its own database.
		pool.SetMaxOpenConns(1)
	}
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Database{DB: pool, postgres: kind == "postgres"}, nil
}
