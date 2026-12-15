package press

import "strings"

// Count Unicode code points after trimming whitespace at both ends.
func titleProblem(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "Title is required."
	}
	if len([]rune(title)) < 3 {
		return "Use at least three characters for the title."
	}
	return ""
}
