// Package testdb starts tests of models and jobs without the web app.
package testdb

import (
	"net/http"
	"testing"

	_ "example.com/blog/db/migrate"
	"example.com/blog/db/setup"
	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/db"
)

func New(t *testing.T) *apptest.Session {
	t.Helper()
	return apptest.New(t, func(*db.Database) http.Handler {
		return http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("use the blog apptest package for HTTP tests")
		})
	}, setup.Systems...)
}
