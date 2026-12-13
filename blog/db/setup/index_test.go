package setup_test

import (
	"testing"

	_ "example.com/blog/db/migrate"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestAuthorIndex(t *testing.T) {
	checkIndex(t, "posts", "index_posts_on_author_id_and_id", "author_id,id")
}

func TestBookmarkOrderIndex(t *testing.T) {
	checkIndex(t, "bookmarks", "index_bookmarks_on_reader_id_and_id", "reader_id,id")
}

func TestReplyPageIndex(t *testing.T) {
	checkIndex(t, "comments", "index_comments_on_post_id_and_id", "post_id,id")
}

func checkIndex(t *testing.T, table, index, want string) {
	t.Helper()
	t.Parallel()
	database := apptest.NewDatabase(t)
	if err := db.Apply(t.Context(), database); err != nil {
		t.Fatal(err)
	}
	query := `SELECT group_concat(c.name, ',' ORDER BY c.seqno)
		FROM pragma_index_list($1) i JOIN pragma_index_info(i.name) c
		WHERE i.name = $2`
	if database.IsPostgres() {
		query = `SELECT string_agg(a.attname, ',' ORDER BY k.ord)
			FROM pg_index i
			CROSS JOIN unnest(i.indkey) WITH ORDINALITY k(num, ord)
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.num
			WHERE i.indrelid = $1::regclass AND i.indexrelid = $2::regclass`
	}
	var columns string
	if err := database.QueryRowContext(t.Context(), query, table, index).Scan(&columns); err != nil || columns != want {
		t.Fatalf("expected index on %s, got %q: %v", want, columns, err)
	}
}
