package view

import (
	"strings"
	"testing"
)

func TestContextualEscaping(t *testing.T) {
	tmpl := MustParse("test", `<a href="{{index . 0}}" title="{{index . 1}}">{{index . 2}}</a>{{index . 3}}`)
	var data Data
	data.Text("javascript:alert(1)")
	data.Text(`" onmouseover="alert(1)`)
	data.Text("<b>untrusted & unsafe</b>")
	data.Include(TrustedHTML("<b>trusted</b>"))
	got, err := tmpl.Render(data).Content()
	if err != nil {
		t.Fatal(err)
	}
	want := `<a href="#ZgotmplZ" title="&#34; onmouseover=&#34;alert(1)">&lt;b&gt;untrusted &amp; unsafe&lt;/b&gt;</a><b>trusted</b>`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestFailedPartial(t *testing.T) {
	var page, row Data
	row.Include(MustParse("bad", "{{index . 0}}").Render(Data{}))
	page.Group()(row)
	got, err := MustParse("page", "partial output").Render(page).Content()
	if got != "" || err == nil || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("got %q, %v", got, err)
	}
}
