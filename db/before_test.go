package db

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestApplyBefore(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	var calls []string
	step := func(v string) migration {
		return migration{v, func(*Migrator) error { calls = append(calls, v); return nil }}
	}
	steps := []migration{step("03"), step("01"), step("02")}
	migrations = slices.Clone(steps)
	ctx := t.Context()
	ordered := []string{"01", "02", "03"}
	for i, version := range ordered {
		calls = nil
		d := isolated(t)
		if err := ApplyBefore(ctx, d, version); err != nil {
			t.Fatal("prepare prefix")
		}
		if err := ApplyBefore(ctx, d, "03"); err == nil {
			t.Fatal("accepted used database")
		}
		checkVersions(t, d, ordered[:i])
		if !slices.Equal(calls, ordered[:i]) {
			t.Fatalf("callbacks before %s: %v", version, calls)
		}
		if err := Apply(ctx, d); err != nil {
			t.Fatal("finish migrations")
		}
		checkVersions(t, d, ordered)
		if !slices.Equal(calls, ordered) {
			t.Fatalf("callbacks after Apply: %v", calls)
		}
	}
	if migrations[0].version != "03" {
		t.Fatal("sorted shared registrations")
	}
	d := isolated(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if !errors.Is(ApplyBefore(canceled, d, "03"), context.Canceled) {
		t.Fatal("expected cancellation")
	}
	for _, v := range []string{"", "0", "02 ", "04", "tram:test"} {
		if ApplyBefore(ctx, d, v) == nil {
			t.Fatal("accepted unknown version")
		}
	}
	for _, extra := range []migration{step("03"), {"04", nil}, step("tram:test")} {
		migrations = append(slices.Clone(steps), extra)
		if ApplyBefore(ctx, d, "02") == nil {
			t.Fatal("accepted invalid registry")
		}
	}
	migrations = slices.Clone(steps)
	found, err := inspectTarget(ctx, d, d.postgres)
	if err != nil || found.tables || found.tracker {
		t.Fatal("invalid request touched database")
	}
	d.SetMaxOpenConns(1)
	runSQL(t, d, "CREATE TEMP TABLE tram_migrations (version TEXT PRIMARY KEY)")
	if ApplyBefore(ctx, d, "03") == nil {
		t.Fatal("accepted temporary tracker")
	}
	checkVersions(t, d, nil)
	runSQL(t, d, "DROP TABLE tram_migrations", "CREATE TABLE existing (id INTEGER)")
	if ApplyBefore(ctx, d, "03") == nil {
		t.Fatal("accepted unrelated table")
	}
	found, err = inspectTarget(ctx, d, d.postgres)
	if err != nil || found.tracker {
		t.Fatal("wrote to a used database")
	}
}

func TestApplyBeforeFailure(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	ctx, d := t.Context(), isolated(t)
	abort := errors.New("stop after create")
	migrations = []migration{
		{"01", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) }},
		{"02", func(m *Migrator) error {
			if err := m.CreateTable("comments", func(*Table) {}); err != nil {
				return err
			}
			return abort
		}},
		{"03", alreadyApplied},
	}
	if !errors.Is(ApplyBefore(ctx, d, "03"), abort) {
		t.Fatal("expected callback failure")
	}
	checkVersions(t, d, []string{"01"})
	runSQL(t, d, "CREATE TABLE comments (id INTEGER)")
}

func checkVersions(t *testing.T, d *Database, want []string) {
	t.Helper()
	rows, err := d.QueryContext(t.Context(), "SELECT version FROM tram_migrations ORDER BY version")
	if err != nil {
		t.Fatal("read recorded versions")
	}
	got, err := Collect(rows, func(r Scanner) (string, error) {
		var version string
		err := r.Scan(&version)
		return version, err
	})
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("recorded versions %v, want %v", got, want)
	}
}

func TestApplyBeforeTemporaryView(t *testing.T) {
	original := migrations
	defer func() { migrations = original }()
	migrations = []migration{
		{"01", func(m *Migrator) error { return m.CreateTable("posts", func(*Table) {}) }},
		{"02", alreadyApplied},
	}
	ctx, d := t.Context(), isolated(t)
	d.SetMaxOpenConns(1)
	// Reading history through this view would skip the only earlier migration.
	runSQL(t, d, "CREATE TEMP VIEW tram_migrations AS SELECT '01' AS version")
	if ApplyBefore(ctx, d, "02") == nil {
		t.Error("accepted a temporary view as migration history")
	}
	runSQL(t, d, "DROP VIEW tram_migrations")
	found, err := inspectTarget(ctx, d, d.postgres)
	if err != nil {
		t.Fatal("inspect database after removing temporary view")
	}
	if found.tables || found.tracker {
		t.Fatalf("expected untouched database, found app tables=%t tracker=%t", found.tables, found.tracker)
	}
	if err := ApplyBefore(ctx, d, "02"); err != nil {
		t.Fatal("prepare database after removing temporary view")
	}
	checkVersions(t, d, []string{"01"})
	runSQL(t, d, "INSERT INTO posts DEFAULT VALUES")
}
