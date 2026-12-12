package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestConditionalView(t *testing.T) {
	parent := t.TempDir()
	if err := New(t.Context(), parent, "reader"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "reader")
	write := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "app/views/pages", name), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("label.html", `{{ view Label(text string) }}
<strong>{{ text }}</strong>`)
	// App names in the signature and if initializer must stay visible in both arms.
	write("stories.html", `{{ view Stories(data1 []bool, published func(bool) bool, title func(string) string, add2 string) }}
{{ if data0 := len(data1); data0 == 0 }}<p>No stories</p>{{ else }}<ul>
{{ for _, row := range data1 }}<li>{{ if published(row) }}
<a href="{{ add2 }}" title="{{ title("link") }}">{{ render Label(title("live")) }}</a>
{{ else }}
<a href="{{ add2 }}">{{ title("draft") }}</a>
{{ end }}{{ if row }}{{ else }} (preview){{ end }}</li>{{ end }}
</ul>{{ end }}<footer>{{ title("end") }}</footer>`)
	write("stories_test.go", `package pages

import "testing"

func TestStories(t *testing.T) {
	check := func(rows []bool, want, calls string) {
		t.Helper()
		var trace string
		published := func(row bool) bool { trace += "?"; return row }
		title := func(key string) string { trace += key; return "<"+key+">\"&" }
		got, err := Stories(rows, published, title, "javascript:alert(1)").Content()
		if err != nil || got != want || trace != calls {
			t.Errorf("rows %v: got %q, %q, %v; want %q, %q", rows, got, trace, err, want, calls)
		}
	}
	const footer = "<footer>&lt;end&gt;&#34;&amp;</footer>"
	check(nil, "<p>No stories</p>"+footer, "end")
	check([]bool{false, true}, "<ul>\n"+
		"<li>\n<a href=\"#ZgotmplZ\">&lt;draft&gt;&#34;&amp;</a>\n (preview)</li>"+
		"<li>\n<a href=\"#ZgotmplZ\" title=\"&lt;link&gt;&#34;&amp;\"><strong>&lt;live&gt;&#34;&amp;</strong></a>\n</li>\n"+
		"</ul>"+footer, "?draft?linkliveend")
}
`)
	for _, args := range [][]string{{"tool", "tram", "generate"}, {"test", "./app/views/pages"}} {
		cmd := exec.CommandContext(t.Context(), "go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
}
