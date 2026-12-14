package main

import "testing"

func TestLiveMode(t *testing.T) {
	t.Setenv("DATABASE_URL", "invalid://unused")
	t.Setenv("BLOG_LIVE", "invalid")
	if err := run(t.Context(), nil); err == nil || err.Error() != "BLOG_LIVE must be database or unset" {
		t.Fatalf("expected a configuration error before database access, got %v", err)
	}
}
