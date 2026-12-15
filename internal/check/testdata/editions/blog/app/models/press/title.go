package press

import "strings"

func titleProblem(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "Title is required."
	}
	return ""
}
