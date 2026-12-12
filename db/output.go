package db

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const dumpHelp = " Set DATABASE_URL to a SQLite filename or PostgreSQL URL. Pass an empty dump path for deployment or a separate db/schema.json for generation."

var (
	errSQLiteURI  = errors.New("cannot verify SQLite side files for a file: URI." + dumpHelp)
	errSQLitePath = errors.New("unsafe SQLite migration target. Keep the database and its side files separate from other SQLite databases." + dumpHelp)
	errDumpPath   = errors.New("unsafe schema dump path. Choose a regular file separate from SQLite databases and their side files." + dumpHelp)
)

// Check before Open can create a database or recover a journal.
func checkMigrationPaths(path, name string) error {
	switch {
	case postgresURL(name), name == ":memory:":
		return checkDumpFile(path)
	case name == "":
		name = defaultDatabase
	case strings.HasPrefix(name, "file:"):
		// SQLite interprets URI escapes and fragments before opening.
		return errSQLiteURI
	}
	resolved, err := filepath.EvalSymlinks(name)
	if err != nil {
		// A dangling link could create a database at an unchecked path.
		if _, err := os.Lstat(name); !os.IsNotExist(err) {
			return errSQLitePath
		}
		resolved = name
	} else if info, err := os.Stat(resolved); err != nil || !info.Mode().IsRegular() {
		return errSQLitePath
	}
	if path != "" {
		if err := checkSQLitePaths(path, resolved); err != nil {
			return err
		}
	}
	if checkSideFile(name) != nil || (resolved != name && checkSideFile(resolved) != nil) {
		return errSQLitePath
	}
	// Even without a dump, SQLite may remove these files on opening or
	// closing the database. Check before the driver can recover a journal.
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		side := resolved + suffix
		info, err := os.Lstat(side)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || checkSQLiteHeader(side, info) != nil {
			return errSQLitePath
		}
	}
	return checkDumpFile(path)
}

// Check the actual main file and its side files before applying any versions.
func checkOpenedSQLite(ctx context.Context, d *Database, path string) error {
	var seq int
	var schema, name string
	if err := d.QueryRowContext(ctx, "PRAGMA database_list").Scan(&seq, &schema, &name); err != nil {
		return err
	}
	if name == "" { // in-memory
		return nil
	}
	return checkSQLitePaths(path, name)
}

// Cleaning link/../file first can name a different file when link
// points into another directory. Keep the original parent for the rename.
func splitPath(path string) (dir, base string) {
	dir, base = filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	return dir, base
}

func checkDumpFile(path string) error {
	if path == "" {
		return nil
	}
	dir, _ := splitPath(path)
	if parent, err := os.Stat(dir); err != nil || !parent.IsDir() {
		return errDumpPath
	}
	out, err := os.Lstat(path)
	if !os.IsNotExist(err) && (err != nil || !out.Mode().IsRegular()) {
		return errDumpPath
	}
	if err := checkSideFile(path); err != nil {
		return err
	}
	return checkSQLiteHeader(path, out)
}

func checkSideFile(path string) error {
	_, base := splitPath(path)
	// A missing or empty file can still be another database's side
	// file. Reserve these names only beside an identifiable SQLite file.
	if i := strings.LastIndexByte(base, '-'); i > 0 {
		switch strings.ToLower(base[i:]) {
		case "-wal", "-shm", "-journal":
			main := strings.TrimSuffix(path, base[i:])
			info, err := os.Stat(main)
			if err != nil && !os.IsNotExist(err) {
				return errDumpPath
			}
			if info != nil && info.Mode().IsRegular() {
				return checkSQLiteHeader(main, info)
			}
		}
	}
	return nil
}

// The caller might have passed an entirely different SQLite database,
// even on PostgreSQL. Leave malformed and interrupted dumps recoverable.
func checkSQLiteHeader(path string, out os.FileInfo) error {
	const magic = "SQLite format 3\x00"
	if out == nil || out.Size() < int64(len(magic)) {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return errDumpPath
	}
	defer f.Close()
	var prefix [len(magic)]byte
	_, err = io.ReadFull(f, prefix[:])
	if err != nil || string(prefix[:]) == magic {
		return errDumpPath
	}
	return nil
}

// Compare parent and name even for missing files, and inode identity
// for existing files (including hard links to active side files).
func checkSQLitePaths(path, resolved string) error {
	dir, base := splitPath(path)
	parent, err := os.Stat(dir)
	if err != nil {
		return errDumpPath
	}
	out, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return errDumpPath
	}
	dbDir, dbBase := splitPath(resolved)
	dbParent, err := os.Stat(dbDir)
	if os.IsNotExist(err) {
		// Open reports the missing database directory.
		return nil
	}
	if err != nil {
		return errDumpPath
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		if os.SameFile(parent, dbParent) && strings.EqualFold(base, dbBase+suffix) {
			return errDumpPath
		}
		if out != nil {
			info, err := os.Stat(resolved + suffix)
			if !os.IsNotExist(err) && (err != nil || os.SameFile(out, info)) {
				return errDumpPath
			}
		}
	}
	return nil
}
