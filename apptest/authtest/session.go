package authtest

import (
	"testing"

	"github.com/tramhq/tram/apptest"
)

// ExpireSessions expires all guest and signed-in sessions in the test database.
// Browser cookies and outstanding password reset codes stay in place.
func ExpireSessions(t *testing.T, s *apptest.Session) {
	t.Helper()
	if _, err := s.DB().ExecContext(s, "UPDATE _tram_auth_sessions SET expires_at=0"); err != nil {
		t.Fatal(err)
	}
}
