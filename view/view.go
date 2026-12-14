// Package view supplies the runtime for Tram's compiled HTML views.
//
// In a new app, save this page as app/views/pages/headlines.html.
//
//	{{ view Headlines(titles []string) }}
//	{{ layout layouts.Page("Headlines") }}
//	{{ if len(titles) == 0 }}
//	  <p>No headlines yet.</p>
//	{{ else }}
//	  <h2>Headlines ({{ len(titles) }})</h2>
//	  <ul>
//	    {{ for _, title := range titles }}
//	      <li>{{ title }}</li>
//	    {{ end }}
//	  </ul>
//	{{ end }}
//
// The first line declares a Go function. The layout wraps the page.
// Use one optional {{ else }} per {{ if }}. Close each if and for with
// {{ end }}. Ordinary expressions accept string, int and int64. Tram
// formats integers in base ten and escapes the text for its HTML context.
//
// Run go tool tram generate after editing the HTML. In a controller,
// return ctx.HTML(pages.Headlines(titles)). Run go tool tram test to
// regenerate and test the app. Go checks both branches at compile time
// and reports bad fields and argument types at their HTML source lines.
package view

import (
	"html/template"
	"strconv"
	"strings"
)

// HTML holds the result of composing a page, including any rendering error.
// Only completed views and explicitly trusted markup can be included verbatim.
type HTML struct {
	markup template.HTML
	err    error
}

func (h HTML) Content() (string, error) { return string(h.markup), h.err }

// TrustedHTML bypasses HTML escaping. Never pass user input.
func TrustedHTML(markup string) HTML { return HTML{markup: template.HTML(markup)} }

// Data contains positional values for a compiled template. The Go compiler
// checks every expression before it reaches here. No model enters the template.
type Data struct {
	values []any
	err    error
}

// Text converts an ordinary view expression to text before contextual escaping.
// The constraint accepts aliases and excludes distinct types such as
// template.HTML. A bare integer literal defaults to int.
func Text[T string | int | int64](value T) string {
	switch v := any(value).(type) {
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	default:
		return v.(string)
	}
}

func (d *Data) Text(s string) { d.values = append(d.values, s) }

func (d *Data) Include(h HTML) {
	if d.err == nil {
		d.err = h.err
	}
	d.values = append(d.values, h.markup)
}

// Group reserves one template slot for a conditional or repeated block.
func (d *Data) Group() func(Data) {
	index := len(d.values)
	var rows [][]any
	d.values = append(d.values, rows)
	return func(row Data) {
		if d.err == nil {
			d.err = row.err
		}
		rows = append(rows, row.values)
		d.values[index] = rows
	}
}

type Template struct{ tmpl *template.Template }

// MustParse is used only for static templates validated by the generator.
func MustParse(name, source string) Template {
	return Template{template.Must(template.New(name).Parse(source))}
}

func (t Template) Render(d Data) HTML {
	if d.err != nil {
		return HTML{err: d.err}
	}
	var b strings.Builder
	if err := t.tmpl.Execute(&b, d.values); err != nil {
		return HTML{err: err}
	}
	return HTML{markup: template.HTML(b.String())}
}
