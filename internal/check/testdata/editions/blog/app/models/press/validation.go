package press

import "strings"

func Problem(title, body string) string {
	if problem := titleProblem(title); problem != "" {
		return problem
	}
	if strings.TrimSpace(body) == "" {
		return "Body is required."
	}
	return ""
}
