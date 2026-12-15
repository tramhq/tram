package apptest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/tramhq/tram/db"
)

// Give each session an empty database on the private server. LIKE omits foreign keys.
func NewDatabase(t *testing.T, systems ...db.SystemSchema) *db.Database {
	return newDatabase(t, t.Context(), nil, systems...)
}

func newDatabase(t *testing.T, ctx context.Context, inherited *InheritedDatabase, systems ...db.SystemSchema) *db.Database {
	if inherited != nil {
		t.Fatal("this fixture does not support inherited databases")
	}
	admin := ReplayDB(t, true)
	name := "trial_" + rand.Text()
	for _, q := range []string{
		"CREATE DATABASE " + name + " CHARACTER SET utf8mb4",
		"CREATE TABLE " + name + ".posts LIKE posts",
		"CREATE TABLE " + name + ".comments LIKE comments",
		"ALTER TABLE " + name + ".comments ADD FOREIGN KEY(post_id) REFERENCES " + name + ".posts(id)",
	} {
		if _, err := admin.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	return connect(t, name, true)
}

func ReplayDB(t *testing.T, parse bool) *db.Database { return connect(t, "tram_test", parse) }

func connect(t *testing.T, name string, parse bool) *db.Database {
	if replaySocket == "" {
		t.Fatal("no private test socket")
	}
	cfg := mysql.NewConfig()
	cfg.User = "root"
	cfg.Net = "unix"
	cfg.Addr = replaySocket
	cfg.ParseTime = parse
	cfg.DBName = name
	c, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	d := sql.OpenDB(c)
	t.Cleanup(func() { d.Close() })
	return &db.Database{DB: d}
}
