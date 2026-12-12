package app

import "net/http"

// Markdown sends the source unchanged as UTF-8 Markdown.
func (c *Context) Markdown(text string) error {
	return c.writeText(http.StatusOK, "text/markdown", text)
}
