package controllers_test

import (
	"testing"

	"example.com/notice/apptest"
)

func TestInheritedPost(t *testing.T) {
	s := apptest.NewWithSQLCounts(t)
	label := s.Fixtures().Label("first")
	const link = "INSERT INTO post_labels (post_id, label_id) VALUES ($1, $2)"
	if _, err := s.DB().ExecContext(s, link, 99, label.ID); err == nil {
		t.Fatal("linked a missing post")
	}
	if _, err := s.DB().ExecContext(s, link, 1, label.ID); err != nil {
		t.Fatal(err)
	}
	var title, name string
	calls := s.CountSQLCalls(func() {
		err := s.DB().QueryRowContext(s, `SELECT posts.title, labels.name FROM post_labels
			JOIN posts ON posts.id = post_id
			JOIN labels ON labels.id = label_id WHERE posts.credit = ''`).Scan(&title, &name)
		if err != nil {
			t.Fatal(err)
		}
	})
	if title != "Harbour" || name != "First Name" || calls != 1 {
		t.Fatalf("got %q, %q in %d calls", title, name, calls)
	}
}
