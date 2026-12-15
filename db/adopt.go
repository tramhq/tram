package db

import (
	"context"
	"errors"
	"slices"
)

// Adopt runs only the first registered app migration on an existing database
// with no recorded Tram versions and at least one application table whose
// name does not start with an underscore. Import all app migrations and
// name the exact first version in lexical order. Run
// [Database.Migrate] separately for later versions and system tables.
//
// Approve the target before every call, including retries. Hold exclusive
// access and use a dedicated, idle pool as for [Database.Migrate]. Before
// the first write, check must verify the expected schema and data using
// read-only queries on that pool. Close all rows before returning. A check
// error stops adoption and is returned unchanged.
//
// Every recorded app version must be registered. Framework versions
// starting with "tram:" need no app registration. If valid history already
// includes first, Adopt succeeds without calling check or replaying the step.
// History alone cannot prove ownership or rule out schema drift.
func (database *Database) Adopt(ctx context.Context, first string, check func(context.Context, *Database) error) error {
	if check == nil {
		return errors.New("Adopt requires a read-only check of the existing schema and data")
	}
	steps := slices.Clone(migrations)
	if err := validateSteps(steps); err != nil {
		return errors.New("Adopt requires valid, distinct migration registrations. Check db/migrate")
	}
	if len(steps) == 0 || steps[0].version != first {
		return errors.New("Adopt requires the exact first registered app version. Import all migrations and check db/migrate")
	}
	if err := database.checkPool(ctx, "Adopt"); err != nil {
		return err
	}
	found, err := inspectTarget(ctx, database, database.postgres)
	if err != nil {
		return err
	}
	if !found.ordinary {
		return errors.New("Adopt requires existing application tables. Use Migrate for a new database")
	}
	applied, err := found.history(ctx, database, database.postgres)
	if err != nil {
		return poolMigrationError(err)
	}
	if applied != nil {
		if !applied[first] {
			return errors.New("the first migration is missing from the recorded history. Verify the database against a trusted backup")
		}
		return nil
	}
	if err := check(ctx, database); err != nil {
		return err
	}
	if err := applySteps(ctx, database, steps[:1], nil, true); err != nil {
		return err
	}
	return verifyHistory(ctx, database, steps[:1], nil)
}
