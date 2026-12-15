package apptest

import (
	"database/sql"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/dbopen"
)

// NewWithSQLCounts enables Response.SQLCalls and Session.CountSQLCalls.
// Make requests one at a time. Keep unrelated work off the same pool.
// Conn.Raw sees a wrapper in these tests.
func NewWithSQLCounts(t *testing.T, router func(*db.Database) http.Handler, systems ...db.SystemSchema) *Session {
	t.Helper()
	return countedSession(t, router, nil, systems...)
}

func countedSession(t *testing.T, router func(*db.Database) http.Handler, inherited *InheritedDatabase, systems ...db.SystemSchema) *Session {
	t.Helper()
	d, c := countedDatabase(t, inherited, systems...)
	s := newSession(t, router, d)
	c.verify(t, d)
	s.counts = c
	return s
}

// NewDatabaseWithSQLCounts sets up a database as in NewDatabase and
// returns a function that counts driver calls during one block of work.
// It follows the rules of [Response.SQLCalls], including calls from other
// goroutines on this pool. Keep unrelated work off the pool and check
// the result of the work too. Conn.Raw sees a wrapper in these tests.
func NewDatabaseWithSQLCounts(t *testing.T, systems ...db.SystemSchema) (*db.Database, func(func()) int64) {
	t.Helper()
	d, c := countedDatabase(t, nil, systems...)
	c.verify(t, d)
	return d, func(f func()) int64 {
		t.Helper()
		return c.count(t, d, f, "use the original test database to count SQL calls")
	}
}

func countedDatabase(t *testing.T, inherited *InheritedDatabase, systems ...db.SystemSchema) (*db.Database, *sqlCounter) {
	t.Helper()
	c := new(sqlCounter)
	ctx := dbopen.Context{Context: t.Context(), Wrap: c.wrap}
	d := newDatabase(t, ctx, inherited, systems...)
	c.pool = d.DB
	return d, c
}

func (c *sqlCounter) verify(t testing.TB, d *db.Database) {
	t.Helper()
	// Exercise the same pool that app queries use before accepting even a
	// zero count. An unconnected counter would make every page look cheap.
	before := c.total.Load()
	var one int
	if err := d.QueryRowContext(t.Context(), "SELECT 1").Scan(&one); err != nil || one != 1 || c.total.Load()-before != 1 {
		t.Fatal("could not verify SQL call counting on the test database")
	}
}

// SQLCalls counts driver Query and Exec attempts on the NewWithSQLCounts
// session pool during this request. This includes prepared executions,
// failures, retries and any overlapping work on that pool, even without
// the request context. It excludes Prepare, Begin, Commit, Rollback,
// separate pools and the form token helper's request.
//
// A fallback to a prepared statement can count twice. One call can execute
// several statements. Calls rejected before reaching the driver and calls
// made directly on an unwrapped connection bypass the counter.
// Check the page contents too.
func (r Response) SQLCalls() int64 {
	r.t.Helper()
	r.assertPage()
	if !r.measured {
		r.t.Fatal("use NewWithSQLCounts and its original database to count SQL calls")
	}
	return r.calls
}

// CountSQLCalls counts driver Query and Exec attempts on this test pool
// during f, using the same driver rules as Response.SQLCalls. It includes
// setup, helper requests and overlapping work on this pool. Wait for each
// expected delivery inside f to include work after the HTTP response.
func (s *Session) CountSQLCalls(f func()) int64 {
	s.t.Helper()
	return s.counts.count(s.t, s.database, f, "use NewWithSQLCounts and its original database to count SQL calls")
}

func (c *sqlCounter) count(t testing.TB, d *db.Database, f func(), message string) int64 {
	t.Helper()
	if c == nil || c.pool != d.DB {
		t.Fatal(message)
	}
	before := c.total.Load()
	f()
	if c.pool != d.DB {
		t.Fatal(message)
	}
	return c.total.Load() - before
}

type sqlCounter struct {
	pool   *sql.DB
	total  atomic.Int64
	active atomic.Bool
}

func (c *sqlCounter) measure(s *Session, handler http.Handler, w http.ResponseWriter, r *http.Request) int64 {
	s.t.Helper()
	if !c.active.CompareAndSwap(false, true) {
		s.t.Fatal("make one request at a time when counting SQL calls")
	}
	defer c.active.Store(false)
	before := c.total.Load()
	handler.ServeHTTP(w, r)
	return c.total.Load() - before
}
