package apptest

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Capture fatal assertions without printing anything from a sensitive page.
type captureFailure struct{ testing.TB }

func (captureFailure) Fatal(args ...any)                 { panic(fmt.Sprint(args...)) }
func (captureFailure) Fatalf(format string, args ...any) { panic(fmt.Sprintf(format, args...)) }

func wantFailure(t *testing.T, message string, check func()) {
	t.Helper()
	defer func() {
		if recover() != message {
			t.Errorf("expected failure with only %q", message)
		}
	}()
	check()
}

func TestOnlyReturnedResponseAcceptsCheckedStatus(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	rec.Header().Set("Cache-Control", "no-store")
	rec.WriteHeader(http.StatusUnprocessableEntity)
	const body = `private <input name="_csrf" type="hidden" value="private">`
	rec.WriteString(body)
	original := Response{t: captureFailure{t}, rec: rec}
	page := original.AssertStatus(422)
	page.AssertHeader("Cache-Control", "no-store")
	if page.Header("Cache-Control") != "no-store" {
		t.Error("expected the checked page's header")
	}
	if page.Body() != body {
		t.Error("expected the checked page's body")
	}
	const mismatch = "want HTTP 200, got 422"
	wantFailure(t, mismatch, func() { original.Body() })
	wantFailure(t, mismatch, func() { original.SQLCalls() })
	wantFailure(t, mismatch, func() { original.Header("Cache-Control") })
	wantFailure(t, mismatch, func() { original.AssertHeader("Cache-Control", "no-store") })
	wantFailure(t, mismatch, func() { original.AssertContains("private") })
	wantFailure(t, mismatch, func() { original.AssertNotContains("absent") })
	wantFailure(t, mismatch, func() { original.FormToken() })
	wantFailure(t, "want HTTP 403, got 422", func() { page.AssertStatus(403) })
	wantFailure(t, "want HTTP 303, got 422", func() { page.AssertRedirect("/") })
	wantFailure(t, "response missing expected text", func() { page.AssertContains("another private value") })
	wantFailure(t, "response contains unexpected text", func() { page.AssertNotContains("private") })
}

func TestFailuresOmitValuesEvenWithoutFormMarkup(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	rec.Header().Set("Location", "/private")
	rec.WriteHeader(http.StatusSeeOther)
	rec.WriteString("private")
	r := Response{t: captureFailure{t}, rec: rec}
	wantFailure(t, "want HTTP 422, got 303", func() { r.AssertStatus(422) })
	wantFailure(t, "unexpected redirect location", func() { r.AssertRedirect("/another-private-value") })
}

func TestCheckedPageStillNeedsHiddenToken(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		"private",
		`<input name=_csrf type=text value=private>`,
		`<input name=_csrf type=hidden>`,
		`<input name=_csrf type=hidden value="">`,
		`<input name=_csrf type=hidden value=" ">`,
		`<input name=_csrf type=text type=hidden value=private>`,
		`<input name=_csrf type=hidden value="private>`,
	} {
		rec := httptest.NewRecorder()
		rec.WriteHeader(http.StatusForbidden)
		rec.WriteString(body)
		r := Response{t: captureFailure{t}, rec: rec}
		page := r.AssertStatus(403)
		wantFailure(t, "missing hidden _csrf input", func() { page.FormToken() })
	}
}

func TestAssertHeaderChecksCommittedValues(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	rec.Header().Set("Set-Cookie", "private")
	rec.Header().Set("X-Empty", "")
	rec.Header().Set("X-Blank", " \t")
	rec.Header().Set("X-Invalid", "private\r\n")
	rec.WriteHeader(http.StatusOK)
	rec.Header().Set("Set-Cookie", "late")
	r := Response{t: captureFailure{t}, rec: rec}
	if r.Header("sEt-coOkIe") != "private" {
		t.Error("expected the committed header")
	}
	for _, name := range []string{"X-Empty", "X-Missing", "X-Blank", "X-Invalid"} {
		wantFailure(t, fmt.Sprintf("expected one nonempty value for header %q", name), func() { r.Header(name) })
	}
	wantFailure(t, "invalid response header name", func() { r.Header("private name") })
	r.AssertHeader("sEt-coOkIe", "private")
	r.AssertHeader("X-Empty", "")
	wantFailure(t, `expected one matching value for header "X-Missing"`, func() {
		r.AssertHeader("X-Missing", "")
	})
	const mismatch = `expected one matching value for header "Set-Cookie"`
	wantFailure(t, mismatch, func() { r.AssertHeader("Set-Cookie", "PRIVATE") })
	wantFailure(t, mismatch, func() { r.AssertHeader("Set-Cookie", "late") })
}

func TestAssertHeaderRejectsRepeatedValues(t *testing.T) {
	t.Parallel()
	for _, second := range []string{"private", "conflicting"} {
		rec := httptest.NewRecorder()
		rec.Header().Add("Set-Cookie", "private")
		rec.Header().Add("Set-Cookie", second)
		rec.WriteHeader(http.StatusOK)
		r := Response{t: captureFailure{t}, rec: rec}
		wantFailure(t, `expected one nonempty value for header "Set-Cookie"`, func() { r.Header("Set-Cookie") })
		wantFailure(t, `expected one matching value for header "Set-Cookie"`, func() {
			r.AssertHeader("Set-Cookie", "private")
		})
	}
}

func TestGetWithHeaderOmitsMalformedInputs(t *testing.T) {
	t.Parallel()
	s := &Session{Context: t.Context(), t: captureFailure{t}}
	wantFailure(t, "invalid request method or path", func() {
		s.GetWithHeader("/%zz?private", "Authorization", "private")
	})
	for _, field := range [][2]string{
		{"private name", "value"},
		{"Authorization", "private\r\nX-Other: value"},
		{"hOsT", "private"},
	} {
		wantFailure(t, "invalid request header", func() {
			s.GetWithHeader("/", field[0], field[1])
		})
	}
}
