package mysqltest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestRails(t *testing.T) {
	admin, socket := startMySQL(t)
	execSQL(t, admin, "CREATE USER editor@localhost, reader@localhost")
	execSQL(t, admin, "GRANT ALL ON tram_test.* TO editor@localhost")
	call := startEditor(t, socket)
	rails := func(action string, data, want any) {
		t.Helper()
		got := call(action, data)
		expected, err := json.Marshal(want)
		check(t, err)
		if string(got) != string(expected) {
			t.Fatalf("Rails %s: got %s, want %s", action, got, expected)
		}
	}
	rails("seed", nil, nil)
	owner := connect(t, socket, "editor")

	// Keep the original seed intact and add one bookmark that would lose
	// precision if any participant decoded the JSON key as a float.
	const id int64 = 1<<53 + 1
	original := seedRows(t, owner, id)
	created := time.Date(2018, 1, 31, 23, 59, 59, 999999000, time.UTC)
	execSQL(t, owner, `INSERT INTO posts
		(id,author_id,slug,title,body,published,lock_version,created_at,updated_at)
		VALUES (?,1,'cafe','Cafe','Text',TRUE,3,?,?)`, id, created, created)
	execSQL(t, owner, `CREATE ALGORITHM=TEMPTABLE VIEW public_posts AS
		SELECT id,title,lock_version,created_at,updated_at FROM posts WHERE published=TRUE`)
	execSQL(t, admin, "GRANT SELECT ON tram_test.public_posts TO reader@localhost")
	reader := connect(t, socket, "reader")
	_, err := reader.Exec("UPDATE public_posts SET title=title WHERE FALSE")
	wantError(t, err, 1142)
	var draft string
	wantError(t, reader.QueryRow("SELECT title FROM posts WHERE id=2").Scan(&draft), 1142)

	path := fmt.Sprintf("/posts/%d", id)
	read := func(title string, revision int) time.Time {
		t.Helper()
		var updated time.Time
		mux := http.NewServeMux()
		mux.HandleFunc("GET /posts/{id}", func(w http.ResponseWriter, r *http.Request) {
			key, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
			check(t, err)
			var found int64
			var name string
			var version int
			var at time.Time
			err = reader.QueryRowContext(r.Context(), "SELECT id,title,lock_version,created_at,updated_at FROM public_posts WHERE id=?", key).
				Scan(&found, &name, &version, &at, &updated)
			if err == sql.ErrNoRows {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, "Not found")
				return
			}
			check(t, err)
			if found != id || found != key || version != revision || at != created {
				t.Fatalf("Go read %d revision %d created %v", found, version, at)
			}
			fmt.Fprint(w, name)
		})
		compare := func(link string, status int, body string) {
			t.Helper()
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, link, nil))
			if w.Code != status || w.Body.String() != body {
				t.Fatalf("Go GET %s: %d %q, want %d %q", link, w.Code, w.Body.String(), status, body)
			}
			rails("get", map[string]string{"path": link}, []any{status, body})
		}
		compare(path, 200, title)
		compare("/posts/2", 404, "Not found")
		var post struct {
			ID                int64
			Author            int64 `json:"author_id"`
			Title, Body, Slug string
			Published         bool
			Updated           time.Time `json:"updated_at"`
		}
		check(t, json.Unmarshal(call("read", map[string]int64{"id": id}), &post))
		if post.ID != id || post.Title != title || post.Updated != updated {
			t.Fatalf("Rails read %+v, Go read %d %q %v", post, id, title, updated)
		}
		if post.Author != 1 || post.Body != "Text" || post.Slug != "cafe" || !post.Published {
			t.Fatalf("title edit changed unrelated fields: %+v", post)
		}
		t.Logf("%s revision %d updated %v", path, revision, updated)
		return updated
	}
	edit := func(revision int, title string) map[string]any {
		return map[string]any{"actor_id": 1, "id": id, "lock_version": revision, "title": title}
	}
	rails("get", map[string]string{"path": path}, []any{200, "Cafe"})
	last := read("Cafe", 3)
	rails("pause_after_read", edit(3, "Lost"), 3)
	for i, title := range []string{"Café", "CAFÉ"} {
		revision := 3 + i
		checkGuard(t, owner, id, revision, title)
		rails("correct", edit(revision, title), "saved")
		if i == 0 {
			rails("resume", nil, "stale")
		}
		now := read(title, revision+1)
		if !now.After(last) {
			t.Fatal("correction did not advance updated_at")
		}
		last = now
	}
	checkTruncation(t, owner, id)
	rails("correct", edit(5, "CAFÉ"), "saved")
	if read("CAFÉ", 5) != last {
		t.Fatal("unchanged retry moved updated_at")
	}

	// Known loss in the original app. Compare with the submitted value
	// before treating a matching post and history entry as a successful edit.
	stored := strings.Repeat("é", 255)
	rails("correct", edit(5, stored+" "), "saved")
	if !read(stored, 6).After(last) {
		t.Fatal("truncated edit did not advance updated_at")
	}
	if got := seedRows(t, owner, id); !slices.Equal(got, original) {
		t.Fatalf("seed changed: got %v, want %v", got, original)
	}
	type change struct {
		post             int64
		revision, author int
		from, to         string
	}
	want := []change{
		{2, 4, 1, "Rain", "Storm"},
		{id, 4, 1, "Cafe", "Café"},
		{id, 5, 1, "Café", "CAFÉ"},
		{id, 6, 1, "CAFÉ", stored},
	}
	rows, err := owner.Query("SELECT post_id,revision,author_id,old_title,new_title FROM title_changes ORDER BY post_id,revision")
	check(t, err)
	defer rows.Close()
	var history []change
	for rows.Next() {
		var c change
		check(t, rows.Scan(&c.post, &c.revision, &c.author, &c.from, &c.to))
		history = append(history, c)
	}
	check(t, rows.Err())
	if !slices.Equal(history, want) {
		t.Fatalf("title history: got %v, want %v", history, want)
	}
	t.Log("known loss: Rails reported saved, but both post and history dropped the trailing space after 255 characters")
}

// A 404 alone cannot distinguish a private draft from a deleted one.
// Compare all seed fields, including the timestamps Rails assigned at creation.
func seedRows(t *testing.T, owner *sql.DB, edited int64) []string {
	t.Helper()
	rows, err := owner.Query(`
		SELECT 'author' AS kind,id,JSON_ARRAY(name,created_at,updated_at) FROM authors
		UNION ALL SELECT 'comment',id,JSON_ARRAY(post_id,body,created_at,updated_at) FROM comments
		UNION ALL SELECT 'post',id,JSON_ARRAY(author_id,slug,title,body,published,lock_version,created_at,updated_at)
			FROM posts WHERE id<>?
		ORDER BY kind,id`, edited)
	check(t, err)
	defer rows.Close()
	var seed []string
	for rows.Next() {
		var kind, fields string
		var id int64
		check(t, rows.Scan(&kind, &id, &fields))
		seed = append(seed, fmt.Sprintf("%s %d %s", kind, id, fields))
	}
	check(t, rows.Err())
	return seed
}

// The column's collation is right for a lookup but loses both corrections
// if used to decide whether an editor changed the title.
func checkGuard(t *testing.T, owner *sql.DB, id int64, revision int, title string) {
	t.Helper()
	tx, err := owner.Begin()
	check(t, err)
	defer tx.Rollback()
	var old string
	check(t, tx.QueryRow("SELECT title FROM posts WHERE id=? AND title=?", id, title).Scan(&old))
	if old == title {
		t.Fatal("expected a spelling change")
	}
	const update = "UPDATE posts SET title=? WHERE id=? AND author_id=1 AND lock_version=?"
	guarded, err := execSQL(t, tx, update+" AND title <> ?", title, id, revision, title).RowsAffected()
	check(t, err)
	plain, err := execSQL(t, tx, update, title, id, revision).RowsAffected()
	check(t, err)
	if guarded != 0 || plain != 1 {
		t.Fatalf("%q to %q changed %d rows with title predicate, %d without", old, title, guarded, plain)
	}
	t.Logf("%q to %q: title <> ? skipped the correction", old, title)
	check(t, tx.Rollback())
}

// A post and its audit row can agree while both lose part of the submission.
func checkTruncation(t *testing.T, owner *sql.DB, id int64) {
	tx, err := owner.Begin()
	check(t, err)
	defer tx.Rollback()
	const update = "UPDATE posts SET title=? WHERE id=?"
	title := strings.Repeat("é", 256)
	_, err = tx.Exec(update, title, id)
	wantError(t, err, 1406)
	execSQL(t, tx, "SET SESSION sql_mode=''")
	execSQL(t, tx, update, title, id)
	execSQL(t, tx, `INSERT INTO title_changes (post_id,revision,author_id,old_title,new_title)
		VALUES (?,6,1,'CAFÉ',?)`, id, title)
	var post, history string
	check(t, tx.QueryRow(`SELECT p.title,c.new_title FROM posts p JOIN title_changes c
		ON p.id=c.post_id WHERE p.id=? AND c.revision=6`, id).Scan(&post, &history))
	if post != strings.Repeat("é", 255) || post != history {
		t.Fatalf("unexpected non-strict result %q, %q", post, history)
	}
	check(t, tx.Rollback())
}

func connect(t *testing.T, socket, user string) *sql.DB {
	t.Helper()
	cfg := mysql.NewConfig()
	cfg.User, cfg.Net, cfg.Addr, cfg.DBName = user, "unix", socket, "tram_test"
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	check(t, cfg.Apply(mysql.Charset("utf8mb4", ""), mysql.AddParam("time_zone", "'+00:00'")))
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = time.Second, 5*time.Second, 5*time.Second
	connector, err := mysql.NewConnector(cfg)
	check(t, err)
	db := sql.OpenDB(connector)
	db.SetMaxIdleConns(0) // Discard session changes when a transaction ends.
	t.Cleanup(func() { db.Close() })
	return db
}

func startEditor(t *testing.T, socket string) func(string, any) json.RawMessage {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "ruby", "../rails/editor/posts.rb", "--mysql-socket", socket)
	// Use the test socket even when the caller has a database configured.
	for _, setting := range os.Environ() {
		if !strings.HasPrefix(setting, "MYSQL_") && !strings.HasPrefix(setting, "DATABASE_URL=") && !strings.HasPrefix(setting, "PGPASSFILE=") {
			cmd.Env = append(cmd.Env, setting)
		}
	}
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	check(t, err)
	out, err := cmd.StdoutPipe()
	check(t, err)
	check(t, cmd.Start())
	t.Cleanup(func() {
		in.Close()
		if err := cmd.Wait(); err != nil {
			t.Errorf("Rails editor: %v", err)
		}
	})
	send, receive := json.NewEncoder(in), json.NewDecoder(out)
	return func(action string, data any) json.RawMessage {
		t.Helper()
		check(t, send.Encode([]any{action, data}))
		var got json.RawMessage
		check(t, receive.Decode(&got))
		return got
	}
}
