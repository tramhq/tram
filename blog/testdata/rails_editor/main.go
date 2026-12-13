// Command rails_editor replays one trusted title correction on the Rails fixture.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tramhq/tram/db"
)

type correction struct {
	ActorID     int64  `json:"actor_id"`
	ID          int64  `json:"id"`
	LockVersion int64  `json:"lock_version"`
	Title       string `json:"title"`
}

func (c correction) save(ctx context.Context, database *db.Database, afterRead func(int64) error) (string, error) {
	var title string
	var version int64
	err := database.QueryRowContext(ctx, `
		SELECT title, lock_version FROM posts
		WHERE id = $1 AND author_id = $2`, c.ID, c.ActorID).Scan(&title, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	if afterRead != nil {
		if err := afterRead(version); err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(c.Title) == "" || db.ValidateText(c.Title) != nil {
		return "invalid", nil
	}

	// The old title for history must come from the submitted revision.
	if c.LockVersion != version {
		return "stale", nil
	}
	// Rails skips the update when the submitted record is unchanged.
	if c.Title == title {
		return "saved", nil
	}

	// Make the guarded update the first statement. A SQLite read transaction
	// cannot become a writer after another connection commits.
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	stamp := time.Now().UTC().Format("2006-01-02 15:04:05.000000")
	result, err := tx.ExecContext(ctx, `
		UPDATE posts SET title = $1, updated_at = $2, lock_version = lock_version + 1
		WHERE id = $3 AND author_id = $4 AND lock_version = $5`,
		c.Title, stamp, c.ID, c.ActorID, c.LockVersion)
	if err != nil {
		return "", err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "stale", nil
	}

	// Rails records this title change in after_update, before commit.
	_, err = tx.ExecContext(ctx, `
		INSERT INTO title_changes (post_id, author_id, revision, old_title, new_title)
		VALUES ($1, $2, $3, $4, $5)`, c.ID, c.ActorID, c.LockVersion+1, title, c.Title)
	if err != nil {
		return "", err
	}
	return "saved", tx.Commit()
}

func pauseAfterRead(version int64) error {
	// Let the replay finish one Rails edit between this lookup and our write.
	if len(os.Args) == 2 && os.Args[1] == "--pause-after-read" {
		fmt.Println(version)
		var next string
		if _, err := fmt.Scanln(&next); err != nil || next != "resume" {
			return errors.New("expected resume after lookup")
		}
	}
	return nil
}

func run(ctx context.Context) error {
	var c correction
	if err := json.NewDecoder(os.Stdin).Decode(&c); err != nil {
		return errors.New("expected a correction on stdin")
	}
	name := os.Getenv("TRAM_EDITOR_DB")
	if strings.TrimSpace(name) == "" {
		return errors.New("set TRAM_EDITOR_DB to the editor fixture")
	}
	if strings.HasPrefix(name, "postgres://") {
		u, err := url.Parse(name)
		if err != nil || strings.Trim(u.Path, "/") == "" {
			return errors.New("expected a named PostgreSQL fixture")
		}
	} else {
		// The harness owns this file for the duration of the replay. db.Open
		// alone would create a new database on a typo.
		path, err := filepath.Abs(name)
		if err != nil {
			return errors.New("invalid SQLite path")
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("expected an existing SQLite fixture")
		}
		name = path
	}
	database, err := db.Open(ctx, name)
	if err != nil {
		return errors.New("cannot open the editor fixture")
	}
	defer database.Close()
	outcome, err := c.save(ctx, database, pauseAfterRead)
	if err != nil {
		return errors.New("cannot correct the fixture post")
	}
	return json.NewEncoder(os.Stdout).Encode(outcome)
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
