package db

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestSQLiteReservesWriterAtBegin(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d, err := Open(ctx, filepath.Join(t.TempDir(), "posts.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.SetMaxOpenConns(2)
	first, err := d.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	// Force a second connection after Open's initial ping.
	second, err := d.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, conn := range []*sql.Conn{first, second} {
		for setting, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 5000} {
			var got int
			if err := conn.QueryRowContext(ctx, "PRAGMA "+setting).Scan(&got); err != nil || got != want {
				t.Fatalf("%s = %d, %v, want %d", setting, got, err, want)
			}
		}
		if _, err := conn.ExecContext(ctx, "PRAGMA busy_timeout = 0"); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]*sql.Conn{{first, second}, {second, first}} {
		writer, err := pair[0].BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer writer.Rollback()
		other, err := pair[1].BeginTx(ctx, nil)
		if err == nil {
			other.Rollback()
			t.Fatal("second writer began before the first released its transaction")
		}
		var busy interface{ Code() int }
		if !errors.As(err, &busy) || busy.Code() != 5 {
			t.Fatalf("want SQLITE_BUSY at begin, got %v", err)
		}
		reader, err := pair[1].BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		if err := reader.Rollback(); err != nil {
			t.Fatal(err)
		}
		if err := writer.Rollback(); err != nil {
			t.Fatal(err)
		}
	}
}
