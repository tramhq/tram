package authtest_test

import (
	"net/http"
	"testing"

	"github.com/tramhq/tram/apptest"
	"github.com/tramhq/tram/apptest/authtest"
	"github.com/tramhq/tram/auth"
	"github.com/tramhq/tram/db"
)

func TestAccountIsLocalToOneSession(t *testing.T) {
	t.Parallel()
	router := func(*db.Database) http.Handler { return http.NewServeMux() }
	a := apptest.New(t, router, auth.Schema)
	b := apptest.New(t, router, auth.Schema)
	first := authtest.Account(a, "First@example.test")
	if first != authtest.Account(a, "first@example.test") {
		t.Fatal("looking up the same email should reuse the fixture")
	}
	if first.ID == authtest.Account(b, first.Email).ID {
		t.Fatal("different sessions shared an account")
	}
}
