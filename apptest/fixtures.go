package apptest

import "github.com/tramhq/tram/db"

// FixtureSet remembers each named record for one model in one test session.
type FixtureSet[T, P any] struct {
	session *Session
	records map[string]T
}

func NewFixtureSet[T, P any](s *Session) *FixtureSet[T, P] {
	return &FixtureSet[T, P]{session: s, records: make(map[string]T)}
}

// CreateQuery is implemented by both model and association queries.
type CreateQuery[T, P any] interface {
	Create(db.Context, P) (T, error)
}

// Get returns the original record on subsequent calls. The first lookup
// uses the same typed Create and validation as the rest of the app.
func (f *FixtureSet[T, P]) Get(name string, query CreateQuery[T, P], definitions map[string]P) T {
	t := f.session.t
	t.Helper()
	record, ok := f.records[name]
	if ok {
		return record
	}
	params, ok := definitions[name]
	if !ok {
		t.Fatalf("unknown %T fixture %q", record, name)
	}
	record, err := query.Create(f.session, params)
	if err != nil {
		t.Fatalf("create %T fixture %q: %v", record, name, err)
	}
	f.records[name] = record
	return record
}

// Fixture caches an app-defined fixture by type and name in one session.
// Use this for records outside the generated model schema.
func Fixture[T any](s *Session, name string, create func() (T, error)) T {
	s.t.Helper()
	type key[T any] string
	k := key[T](name)
	if record, ok := s.fixtures[k]; ok {
		return *record.(*T)
	}
	record, err := create()
	if err != nil {
		s.t.Fatalf("create %T fixture %q: %v", record, name, err)
	}
	s.fixtures[k] = &record
	return record
}
