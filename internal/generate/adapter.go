package generate

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/tramhq/tram/internal/schema"
)

func adapter(in input, out files) error {
	var fields, initializers strings.Builder
	constructor, alias := "apptest", ""
	if in.Inherited {
		constructor = "inheritedDatabase()"
		alias = "type InheritedDatabase = apptest.InheritedDatabase\n"
	}
	modelsImport := ""
	setupImport, systems := "", ""
	if in.Setup {
		setupImport = fmt.Sprintf("%q\n", in.Module+"/db/setup")
		systems = ", setup.Systems..."
		// Handwritten fixtures can use the same isolated systems as requests.
		fields.WriteString("session *apptest.Session\n")
		initializers.WriteString("session: s,\n")
	}
	// Only storage depends on the schema. Fixture methods are editable app
	// code and need not exist (or compile) to regenerate this adapter.
	for _, table := range slices.Sorted(maps.Keys(in.Tables)) {
		if schema.ReferenceCount(in.Tables[table]) > 1 {
			continue
		}
		if modelsImport == "" {
			modelsImport = fmt.Sprintf("%q\n", in.Module+"/app/models")
		}
		name := exported(singular(table))
		args := fmt.Sprintf("[models.%s, models.%sParams]", name, name)
		fmt.Fprintf(&fields, "%s *apptest.FixtureSet%s\n", table, args)
		fmt.Fprintf(&initializers, "%s: apptest.NewFixtureSet%s(s),\n", table, args)
	}
	out["apptest/app_gen.go"] = fmt.Sprintf(`package apptest

import (
 "testing"

 %s_ %q
 %s%q
 "github.com/tramhq/tram/apptest"
)

type Form = apptest.Form
type File = apptest.File
%s
type Session struct {
 *apptest.Session
 fixtures Fixtures
}

type Fixtures struct {
 t *testing.T
 %s}

func New(t *testing.T) *Session {
 t.Helper()
 return withFixtures(t, %s.New(t, router.New%s))
}

// NewWithSQLCounts enables Response.SQLCalls. Make requests one at a time
// and keep other work off this test database while a request runs.
func NewWithSQLCounts(t *testing.T) *Session {
 t.Helper()
 return withFixtures(t, %s.NewWithSQLCounts(t, router.New%s))
}

func withFixtures(t *testing.T,s *apptest.Session) *Session {
 return &Session{Session: s, fixtures: Fixtures{
  t: t,
  %s}}
}

// NewBrowser opens a signed-out browser on the same test app.
// Use the browsers in turn. They share fixtures, data and test fakes.
func (s *Session) NewBrowser() *Session {
 s.fixtures.t.Helper()
 return &Session{Session: s.Session.NewBrowser(), fixtures: s.fixtures}
}

func NewReader(t *testing.T) (*apptest.Reader, *apptest.Source) {
 t.Helper()
 return apptest.NewReader(t, router.New)
}

func (s *Session) Fixtures() *Fixtures { return &s.fixtures }

func Last[T any](s *Session, query apptest.LastQuery[T]) T {
 s.fixtures.t.Helper()
 return apptest.Last(s.Session, query)
}
`, modelsImport, in.Module+"/db/migrate", setupImport, in.Module+"/internal/router", alias, fields.String(), constructor, systems, constructor, systems, initializers.String())
	return nil
}
