package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Use the blog's real model and path packages. Require diagnostics for each
// bad expression at the original HTML line, in both branches inside a loop.
func TestViewDiagnostics(t *testing.T) {
	const src = `{{ view Broken(posts []models.Post) }}
{{ for _, p := range posts }}
{{ if title := p.Title; title != "" }}
{{ p.Titel }}
{{ routes.PostPath(p.Title) }}
{{ else }}
{{ routes.MissingPath(p.ID) }}
{{ render title }}
{{ end }}
{{ end }}
`
	code, err := compileView("example.com/blog", "app/views/posts/broken.html", src)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	changes, err := pass{}.preflight(t.Context(), root.FS(), files{"broken_gen.go": code})
	if err != nil {
		t.Fatal(err)
	}
	if err := write(t.Context(), root, changes); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "build", filepath.Join(dir, "broken_gen.go"))
	cmd.Dir = "../../blog"
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("invalid view built")
	}
	for _, want := range []string{"broken.html:4", "Titel", "broken.html:5", "int64", "broken.html:7", "MissingPath", "broken.html:8", "view.HTML"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("missing %q in %s", want, output)
		}
	}
}

func TestInvalidViews(t *testing.T) {
	for _, body := range []string{"{{ end }}", "{{ if true }}", "{{ bad. }}", "{{", "<a href=\"{{ title }}", "{{ layout broken }}\n"} {
		if _, err := compileView("example.org/app", "app/views/posts/index.html", "{{ view Index(title string) }}\n"+body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestInvalidViewElse(t *testing.T) {
	for _, test := range []struct{ body, location string }{
		{"{{ else }}", "line 2:"},
		{"{{ if true }}\n{{ else }}\n{{ else }}{{ end }}", "line 4:"},
		{"{{ if true }}{{ for range 2 }}\n{{ else }}{{ end }}{{ end }}", "line 3:"},
		{"{{ if true }}\n{{ else if false }}{{ end }}", "line 3:"},
		{"{{ if true }}\n{{ else extra }}{{ end }}", "line 3:"},
	} {
		_, err := compileView("example.org/app", "app/views/posts/index.html", "{{ view Index() }}\n"+test.body)
		if err == nil || !strings.Contains(err.Error(), test.location) {
			t.Errorf("%q: want error at %s, got %v", test.body, test.location, err)
		}
	}
}

func TestViewLocals(t *testing.T) {
	local := viewLocals("Page(add2, add2_ string)", "layouts.Page(data1, ", `
data2 {{ if data0 := mydata2; data0 != "add1" }}{{ data2β }}{{ end }}`)
	for _, test := range []struct {
		base string
		n    int
		want string
	}{
		{"add", 2, "add2__"},
		{"data", 1, "data1_"},
		{"data", 0, "data0_"},
		{"data", 2, "data2"},
		{"add", 1, "add1"},
	} {
		if got := local(test.base, test.n); got != test.want {
			t.Errorf("%s%d: got %q, want %q", test.base, test.n, got, test.want)
		}
	}
}

func TestViewInteger(t *testing.T) {
	const src = `{{ view Reading(title string, minutes []int64) }}
<h1>{{ title }}</h1>
<p data-limit="{{ 7 }}">Readings: {{ len(minutes) }}</p>
<p>Use {title} to show "{{ title }}" in the link.</p>
{{ for _, n := range minutes }}<span title="{{ title }}">{{ n }}</span>{{ end }}`
	code, err := compileView("example.com/blog", "app/views/posts/reading.html", src)
	if err != nil {
		t.Fatal(err)
	}
	const check = `package posts
import "testing"

func TestReading(t *testing.T) {
	got, err := Reading("<&\"", []int64{-1 << 63, 0, 1<<63 - 1}).Content()
	const want = "<h1>&lt;&amp;&#34;</h1>\n" +
		"<p data-limit=\"7\">Readings: 3</p>\n" +
		"<p>Use {title} to show \"&lt;&amp;&#34;\" in the link.</p>\n" +
		"<span title=\"&lt;&amp;&#34;\">-9223372036854775808</span>" +
		"<span title=\"&lt;&amp;&#34;\">0</span>" +
		"<span title=\"&lt;&amp;&#34;\">9223372036854775807</span>"
	if err != nil || got != want {
		t.Fatalf("got %q, %v", got, err)
	}
}
`
	dir := t.TempDir()
	view := filepath.Join(dir, "reading_gen.go")
	test := filepath.Join(dir, "reading_test.go")
	if err := os.WriteFile(view, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, []byte(check), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "go", "test", view, test).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestViewTextDiagnostics(t *testing.T) {
	const src = `{{ view Broken(post struct{ Title string }, body view.HTML, s Label, n Count) }}
{{ 1.5 }}
{{ false }}
{{ post }}
{{ body }}
{{ int32(7) }}
{{ render int64(7) }}
{{ s }}
{{ n }}
{{ Rank(7) }}`
	code, err := compileView("example.com/blog", "app/views/posts/broken.html", src)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "broken_gen.go")
	code += "\ntype Label string\ntype Count int64\ntype Rank int\n"
	if err := os.WriteFile(file, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "go", "build", file).CombinedOutput()
	if err == nil {
		t.Fatal("invalid view built")
	}
	for _, line := range []string{"2", "3", "4", "5", "6", "7", "8", "9", "10"} {
		if !strings.Contains(string(out), "broken.html:"+line+":") {
			t.Errorf("missing diagnostic on line %s in %s", line, out)
		}
	}
}
