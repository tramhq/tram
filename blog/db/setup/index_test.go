package setup_test

import (
	"testing"

	_ "example.com/blog/db/migrate"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func TestAuthorIndex(t *testing.T) {
	t.Parallel()
	database := apptest.NewDatabase(t)
	if err := db.Apply(t.Context(), database); err != nil {
		t.Fatal(err)
	}
	query := `SELECT group_concat(c.name, ',' ORDER BY c.seqno)
		FROM pragma_index_list('posts') i JOIN pragma_index_info(i.name) c
		WHERE i.name = 'index_posts_on_author_id_and_id'`
	if database.IsPostgres() {
		query = `SELECT string_agg(a.attname, ',' ORDER BY k.ord)
			FROM pg_index i
			CROSS JOIN unnest(i.indkey) WITH ORDINALITY k(num, ord)
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.num
			WHERE i.indrelid = 'posts'::regclass AND i.indexrelid = 'index_posts_on_author_id_and_id'::regclass`
	}
	var columns string
	if err := database.QueryRowContext(t.Context(), query).Scan(&columns); err != nil || columns != "author_id,id" {
		t.Fatalf("expected index on author_id,id, got %q: %v", columns, err)
	}
}
