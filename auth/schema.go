package auth

import (
	"context"
	"fmt"

	"github.com/tramhq/tram/db"
)

// Schema installs Tram's private auth tables. Pass it to db.Migrate.
func Schema(ctx context.Context, database *db.Database) ([]string, error) {
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	install := func(version string, statements ...string) error {
		result, err := tx.ExecContext(ctx, "INSERT INTO tram_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING", version)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 0 {
			return err
		}
		// A collision with an app table must fail and roll back the marker.
		for _, q := range statements {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("auth: install %s: %w", version, err)
			}
		}
		return nil
	}
	if err := install("tram:auth:v1",
		`CREATE TABLE _tram_auth_accounts (
				id TEXT PRIMARY KEY NOT NULL, email TEXT NOT NULL,
				development BOOLEAN NOT NULL, salt BYTEA NOT NULL, verifier BYTEA NOT NULL,
				attempts INTEGER NOT NULL DEFAULT 0, retry_at BIGINT NOT NULL DEFAULT 0,
				UNIQUE (development, email)
			)`,
		`CREATE TABLE _tram_auth_sessions (
				digest BYTEA PRIMARY KEY NOT NULL, development BOOLEAN NOT NULL,
				account_id TEXT REFERENCES _tram_auth_accounts(id),
				expires_at BIGINT NOT NULL
			)`,
		"CREATE INDEX _tram_auth_expiry ON _tram_auth_sessions (expires_at)",
	); err != nil {
		return nil, err
	}
	if err := install("tram:auth:v2",
		`CREATE TABLE _tram_auth_resets (
			account_id TEXT PRIMARY KEY NOT NULL REFERENCES _tram_auth_accounts(id),
			digest BYTEA UNIQUE NOT NULL, expires_at BIGINT NOT NULL, retry_at BIGINT NOT NULL
		)`,
	); err != nil {
		return nil, err
	}
	for _, q := range []string{
		"SELECT id, email, development, salt, verifier, attempts, retry_at FROM _tram_auth_accounts WHERE false",
		"SELECT digest, development, account_id, expires_at FROM _tram_auth_sessions WHERE false",
		"SELECT account_id, digest, expires_at, retry_at FROM _tram_auth_resets WHERE false",
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return nil, fmt.Errorf("auth: check installation: %w", err)
		}
	}
	return []string{"_tram_auth_accounts", "_tram_auth_sessions", "_tram_auth_resets"}, tx.Commit()
}
